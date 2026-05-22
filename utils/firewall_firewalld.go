//go:build linux

package utils

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type FirewalldBackend struct{}

func NewFirewalldBackend() *FirewalldBackend {
	return &FirewalldBackend{}
}

func (b *FirewalldBackend) Name() string { return "firewalld" }

func (b *FirewalldBackend) AddRule(rule Rule) error {
	args := []string{"--permanent"}

	if rule.SourceIP != "" || rule.DestIP != "" {
		rich := buildRichRule(rule)
		args = append(args, "--add-rich-rule", rich)
	} else if (rule.Protocol == TCP || rule.Protocol == UDP) && rule.Port > 0 {
		args = append(args, "--add-port="+strconv.Itoa(rule.Port)+"/"+string(rule.Protocol))
	} else {
		rich := buildRichRule(rule)
		args = append(args, "--add-rich-rule", rich)
	}

	if err := exec.Command("firewall-cmd", args...).Run(); err != nil {
		return fmt.Errorf("添加规则失败: %v", err)
	}
	exec.Command("firewall-cmd", "--reload").Run()
	return nil
}

func (b *FirewalldBackend) DeleteRule(rule Rule) error {
	args := []string{"--permanent"}

	if rule.SourceIP != "" || rule.DestIP != "" {
		rich := buildRichRule(rule)
		args = append(args, "--remove-rich-rule", rich)
	} else if (rule.Protocol == TCP || rule.Protocol == UDP) && rule.Port > 0 {
		args = append(args, "--remove-port="+strconv.Itoa(rule.Port)+"/"+string(rule.Protocol))
	} else {
		rich := buildRichRule(rule)
		args = append(args, "--remove-rich-rule", rich)
	}

	if err := exec.Command("firewall-cmd", args...).Run(); err != nil {
		return fmt.Errorf("删除规则失败: %v", err)
	}
	exec.Command("firewall-cmd", "--reload").Run()
	return nil
}

func (b *FirewalldBackend) ListRules(direction Direction) ([]Rule, error) {
	// Firewalld manages inbound rules primarily, outbound is not separately managed
	if direction == Outbound {
		return []Rule{}, nil
	}

	out, err := exec.Command("firewall-cmd", "--list-all").Output()
	if err != nil {
		return nil, fmt.Errorf("列出规则失败: %v", err)
	}

	var rules []Rule
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "ports:") {
			portRules := parseFirewalldPorts(line[len("ports:"):], direction)
			rules = append(rules, portRules...)
		} else if strings.HasPrefix(line, "rich rules:") {
			richRules := parseRichRules(line[len("rich rules:"):], direction)
			rules = append(rules, richRules...)
		} else if strings.HasPrefix(line, "rule ") {
			rule := parseSingleRichRule(line, direction)
			if rule != nil {
				rules = append(rules, *rule)
			}
		}
	}
	return rules, nil
}

func (b *FirewalldBackend) ClearRules(direction Direction) error {
	// Firewalld manages inbound rules primarily
	if direction == Outbound {
		return nil
	}

	out, err := exec.Command("firewall-cmd", "--list-all").Output()
	if err != nil {
		return fmt.Errorf("查询规则失败: %v", err)
	}

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "ports:") {
			portsStr := strings.TrimSpace(line[len("ports:"):])
			for _, p := range strings.Split(portsStr, " ") {
				p = strings.TrimSpace(p)
				if p != "" {
					exec.Command("firewall-cmd", "--permanent", "--remove-port="+p).Run()
				}
			}
		}
		rich := extractRichRuleFromLine(line)
		if rich != "" {
			for _, r := range strings.Split(rich, ",") {
				r = strings.TrimSpace(r)
				if r != "" {
					exec.Command("firewall-cmd", "--permanent", "--remove-rich-rule", r).Run()
				}
			}
		}
	}
	exec.Command("firewall-cmd", "--reload").Run()
	return nil
}

func (b *FirewalldBackend) SetDefaultPolicy(direction Direction, policy Policy) error {
	if direction == Outbound {
		return fmt.Errorf("firewalld 不支持单独设置出站默认策略")
	}
	target := "--set-target=ACCEPT"
	if policy == Drop {
		target = "--set-target=%%REJECT%%"
	}
	if err := exec.Command("firewall-cmd", "--permanent", "--zone=public", target).Run(); err != nil {
		return fmt.Errorf("设置默认策略失败: %v", err)
	}
	exec.Command("firewall-cmd", "--reload").Run()
	return nil
}

func buildRichRule(rule Rule) string {
	target := "ACCEPT"
	if rule.Policy == Drop {
		target = "DROP"
	}

	parts := []string{"rule", "family=ipv4"}
	if rule.SourceIP != "" {
		parts = append(parts, "source address="+rule.SourceIP)
	}
	if rule.DestIP != "" {
		parts = append(parts, "destination address="+rule.DestIP)
	}
	parts = append(parts, string(rule.Protocol))
	if (rule.Protocol == TCP || rule.Protocol == UDP) && rule.Port > 0 {
		parts = append(parts, fmt.Sprintf("port=%d", rule.Port))
	}
	parts = append(parts, target)
	return strings.Join(parts, " ")
}

func parseRichRules(text string, direction Direction) []Rule {
	var rules []Rule
	for _, part := range strings.Split(text, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		rule := parseSingleRichRule(part, direction)
		if rule != nil {
			rules = append(rules, *rule)
		}
	}
	return rules
}

func parseSingleRichRule(text string, direction Direction) *Rule {
	text = strings.TrimSpace(text)
	if !strings.Contains(text, "rule") {
		return nil
	}
	rule := &Rule{Direction: direction, Protocol: ALL, Policy: Drop}

	if idx := strings.Index(text, "source address="); idx >= 0 {
		rest := text[idx+len("source address="):]
		if end := strings.IndexByte(rest, ' '); end > 0 {
			rule.SourceIP = rest[:end]
		} else {
			rule.SourceIP = rest
		}
	}
	if idx := strings.Index(text, "destination address="); idx >= 0 {
		rest := text[idx+len("destination address="):]
		if end := strings.IndexByte(rest, ' '); end > 0 {
			rule.DestIP = rest[:end]
		} else {
			rule.DestIP = rest
		}
	}
	for _, p := range []Protocol{TCP, UDP, ICMP} {
		if strings.Contains(text, " "+string(p)+" ") || strings.Contains(text, "protocol=\""+string(p)+"\"") {
			rule.Protocol = p
			break
		}
	}
	if idx := strings.Index(text, "port="); idx >= 0 {
		rest := text[idx+5:]
		var portStr string
		if end := strings.IndexByte(rest, ' '); end > 0 {
			portStr = rest[:end]
		} else {
			portStr = rest
		}
		portStr = strings.Trim(portStr, "\"")
		if p, err := strconv.Atoi(portStr); err == nil {
			rule.Port = p
		}
	}
	if strings.Contains(text, "ACCEPT") {
		rule.Policy = Accept
	}
	return rule
}

func extractRichRuleFromLine(line string) string {
	idx := strings.Index(line, "rule ")
	if idx < 0 {
		return ""
	}
	return strings.TrimSpace(line[idx:])
}

func parseFirewalldPorts(text string, direction Direction) []Rule {
	var rules []Rule
	for _, part := range strings.Split(text, " ") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		// format: port/protocol e.g. "80/tcp", "443/udp"
		slashIdx := strings.Index(part, "/")
		if slashIdx < 0 {
			continue
		}
		portStr := part[:slashIdx]
		proto := part[slashIdx+1:]
		port, err := strconv.Atoi(portStr)
		if err != nil {
			continue
		}
		rules = append(rules, Rule{
			Direction: direction,
			Protocol:  Protocol(proto),
			Port:      port,
			Policy:    Accept,
		})
	}
	return rules
}
