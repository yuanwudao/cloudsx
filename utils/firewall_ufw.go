//go:build linux

package utils

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

type UfwBackend struct{}

func NewUfwBackend() *UfwBackend {
	return &UfwBackend{}
}

func (b *UfwBackend) Name() string { return "ufw" }

func (b *UfwBackend) AddRule(rule Rule) error {
	args := []string{}
	if rule.Direction == Inbound {
		args = append(args, "allow")
	} else {
		args = append(args, "allow", "out")
	}

	if rule.SourceIP != "" {
		args = append(args, "from", rule.SourceIP)
	}
	if (rule.Protocol == TCP || rule.Protocol == UDP) && rule.Port > 0 {
		if rule.DestIP != "" {
			args = append(args, "to", rule.DestIP, "port", strconv.Itoa(rule.Port))
		} else {
			args = append(args, "to", "any", "port", strconv.Itoa(rule.Port))
		}
	} else if rule.DestIP != "" {
		args = append(args, "to", rule.DestIP)
	}
	if rule.Protocol != ALL && rule.Protocol != "" {
		args = append(args, "proto", string(rule.Protocol))
	}
	if rule.Policy == Drop {
		args[0] = "deny"
	}
	if rule.Comment != "" {
		args = append(args, "comment", rule.Comment)
	}

	if err := exec.Command("ufw", args...).Run(); err != nil {
		return fmt.Errorf("添加规则失败: %v", err)
	}
	return nil
}

func (b *UfwBackend) DeleteRule(rule Rule) error {
	prefix := "allow"
	if rule.Policy == Drop {
		prefix = "deny"
	}

	args := []string{"delete", prefix}
	if rule.Direction == Outbound {
		args = append(args, "out")
	}

	if rule.SourceIP != "" {
		args = append(args, "from", rule.SourceIP)
	}
	if (rule.Protocol == TCP || rule.Protocol == UDP) && rule.Port > 0 {
		if rule.DestIP != "" {
			args = append(args, "to", rule.DestIP, "port", strconv.Itoa(rule.Port))
		} else {
			args = append(args, "to", "any", "port", strconv.Itoa(rule.Port))
		}
	} else if rule.DestIP != "" {
		args = append(args, "to", rule.DestIP)
	}
	if rule.Protocol != ALL && rule.Protocol != "" {
		args = append(args, "proto", string(rule.Protocol))
	}

	out, err := exec.Command("ufw", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("删除规则失败: %v, output: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func (b *UfwBackend) ListRules(direction Direction) ([]Rule, error) {
	out, err := exec.Command("ufw", "status", "numbered").Output()
	if err != nil {
		return nil, fmt.Errorf("列出规则失败: %v", err)
	}

	var rules []Rule
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "[") {
			continue
		}
		rule := parseUfwLine(line, direction)
		if rule != nil {
			rules = append(rules, *rule)
		}
	}
	return rules, nil
}

func (b *UfwBackend) ClearRules(direction Direction) error {
	out, err := exec.Command("ufw", "status", "numbered").Output()
	if err != nil {
		return fmt.Errorf("查询规则失败: %v", err)
	}

	var nums []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "[") {
			continue
		}
		isOut := strings.Contains(line, " OUT ")
		if direction == Inbound && !isOut || direction == Outbound && isOut {
			end := strings.Index(line, "]")
			if end > 1 {
				nums = append(nums, strings.TrimSpace(line[1:end]))
			}
		}
	}

	for i := len(nums) - 1; i >= 0; i-- {
		exec.Command("ufw", "--force", "delete", nums[i]).Run()
	}
	return nil
}

func (b *UfwBackend) SetDefaultPolicy(direction Direction, policy Policy) error {
	target := "allow"
	if policy == Drop {
		target = "deny"
	}

	var args []string
	if direction == Inbound {
		args = []string{"default", target, "incoming"}
	} else {
		args = []string{"default", target, "outgoing"}
	}

	out, err := exec.Command("ufw", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("设置默认策略失败: %v, output: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func parseUfwLine(line string, direction Direction) *Rule {
	if !strings.HasPrefix(line, "[") {
		return nil
	}

	text := line
	if idx := strings.Index(line, "] "); idx >= 0 {
		text = line[idx+2:]
	}
	text = strings.TrimSpace(text)

	rule := &Rule{Direction: direction, Protocol: ALL, Policy: Accept}

	isOut := strings.Contains(text, " ALLOW OUT ") || strings.Contains(text, " DENY OUT ")
	if direction == Inbound && isOut {
		return nil
	}
	if direction == Outbound && !isOut {
		return nil
	}

	if strings.Contains(text, " DENY ") {
		rule.Policy = Drop
	}

	for _, p := range []string{"tcp", "udp", "icmp"} {
		if strings.Contains(text, "/"+p) {
			rule.Protocol = Protocol(p)
			break
		}
	}

	// Parse port from leading "80/tcp" format in UFW columnar output
	if rule.Port == 0 && len(text) > 0 && text[0] >= '0' && text[0] <= '9' {
		slashIdx := strings.Index(text, "/")
		if slashIdx > 0 {
			if p, err := strconv.Atoi(text[:slashIdx]); err == nil {
				rule.Port = p
			}
		}
	}

	if idx := strings.Index(text, "from "); idx >= 0 {
		rest := text[idx+5:]
		if end := strings.IndexByte(rest, ' '); end > 0 {
			rule.SourceIP = rest[:end]
		}
	}

	// Parse "to <ip>" but not "to any port"
	if idx := strings.Index(text, "to "); idx >= 0 {
		rest := text[idx+3:]
		if !strings.HasPrefix(rest, "any ") && rest != "any" {
			if end := strings.IndexByte(rest, ' '); end > 0 {
				rule.DestIP = rest[:end]
			} else {
				rule.DestIP = rest
			}
		}
	}

	if idx := strings.Index(text, "port "); idx >= 0 {
		rest := text[idx+5:]
		var portStr string
		if end := strings.IndexByte(rest, ' '); end > 0 {
			portStr = rest[:end]
		} else {
			portStr = rest
		}
		portStr = strings.TrimSuffix(portStr, "/tcp")
		portStr = strings.TrimSuffix(portStr, "/udp")
		if p, err := strconv.Atoi(portStr); err == nil {
			rule.Port = p
		}
	}

	return rule
}
