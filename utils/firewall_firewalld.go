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
	out, err := exec.Command("firewall-cmd", "--list-all").Output()
	if err != nil {
		return nil, fmt.Errorf("列出规则失败: %v", err)
	}

	var rules []Rule
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "rich rules:") {
			rules = parseRichRules(line[len("rich rules:"):], direction)
			break
		}
	}
	return rules, nil
}

func (b *FirewalldBackend) ClearRules(direction Direction) error {
	out, err := exec.Command("firewall-cmd", "--list-all").Output()
	if err != nil {
		return fmt.Errorf("查询规则失败: %v", err)
	}

	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		rich := extractRichRuleFromLine(line)
		if rich != "" {
			exec.Command("firewall-cmd", "--permanent", "--remove-rich-rule", rich).Run()
		}
	}
	exec.Command("firewall-cmd", "--reload").Run()
	return nil
}

func (b *FirewalldBackend) SetDefaultPolicy(direction Direction, policy Policy) error {
	target := "ACCEPT"
	if policy == Drop {
		target = "DROP"
	}
	chain := "INPUT"
	if direction == Outbound {
		chain = "OUTPUT"
	}
	exec.Command("firewall-cmd", "--permanent", "--direct", "--add-chain-pkt-type", "ipv4", chain, target).Run()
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
		if strings.Contains(text, " "+string(p)+" ") {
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
