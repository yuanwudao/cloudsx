//go:build linux

package utils

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/coreos/go-iptables/iptables"
)

type IPTablesSecurityGroup struct {
	ipt     *iptables.IPTables
	version iptables.Protocol
	table   string
}

func NewIPTablesSecurityGroup(version string) (*IPTablesSecurityGroup, error) {
	var proto iptables.Protocol
	switch version {
	case "ipv4":
		proto = iptables.ProtocolIPv4
	case "ipv6":
		proto = iptables.ProtocolIPv6
	default:
		return nil, fmt.Errorf("不支持的协议版本: %s", version)
	}

	ipt, err := iptables.NewWithProtocol(proto)
	if err != nil {
		return nil, fmt.Errorf("初始化iptables失败: %v", err)
	}
	return &IPTablesSecurityGroup{
		ipt:     ipt,
		version: proto,
		table:   "filter",
	}, nil
}

func (sg *IPTablesSecurityGroup) Name() string { return "iptables" }

func (sg *IPTablesSecurityGroup) getChainByDirection(direction Direction) string {
	switch direction {
	case Inbound:
		return "INPUT"
	case Outbound:
		return "OUTPUT"
	default:
		return "INPUT"
	}
}

func (sg *IPTablesSecurityGroup) AddRule(rule Rule) error {
	chain := sg.getChainByDirection(rule.Direction)
	target := strings.ToUpper(string(rule.Policy))

	var rulespec []string
	rulespec = append(rulespec, "-p", string(rule.Protocol))

	if rule.SourceIP != "" {
		rulespec = append(rulespec, "-s", rule.SourceIP)
	}
	if rule.DestIP != "" {
		rulespec = append(rulespec, "-d", rule.DestIP)
	}
	if (rule.Protocol == TCP || rule.Protocol == UDP) && rule.Port > 0 {
		rulespec = append(rulespec, "--dport", strconv.Itoa(rule.Port))
	}
	rulespec = append(rulespec, "-j", target)
	if rule.Comment != "" {
		rulespec = append(rulespec, "-m", "comment", "--comment", rule.Comment)
	}

	if len(rulespec) == 0 {
		return fmt.Errorf("规则参数不能为空")
	}

	err := sg.ipt.Append(sg.table, chain, rulespec...)
	if err != nil {
		return fmt.Errorf("添加规则失败: %v, 规则: %v", err, rulespec)
	}
	return nil
}

func (sg *IPTablesSecurityGroup) DeleteRule(rule Rule) error {
	chain := sg.getChainByDirection(rule.Direction)
	target := strings.ToUpper(string(rule.Policy))

	var rulespec []string
	rulespec = append(rulespec, "-p", string(rule.Protocol))

	if rule.SourceIP != "" {
		rulespec = append(rulespec, "-s", rule.SourceIP)
	}
	if rule.DestIP != "" {
		rulespec = append(rulespec, "-d", rule.DestIP)
	}
	if (rule.Protocol == TCP || rule.Protocol == UDP) && rule.Port > 0 {
		rulespec = append(rulespec, "--dport", strconv.Itoa(rule.Port))
	}
	rulespec = append(rulespec, "-j", target)
	if rule.Comment != "" {
		rulespec = append(rulespec, "-m", "comment", "--comment", rule.Comment)
	}

	if len(rulespec) == 0 {
		return fmt.Errorf("规则参数不能为空")
	}

	err := sg.ipt.Delete(sg.table, chain, rulespec...)
	if err != nil {
		return fmt.Errorf("删除规则失败: %v, 规则: %v", err, rulespec)
	}
	return nil
}

func (sg *IPTablesSecurityGroup) ListRules(direction Direction) ([]Rule, error) {
	chain := sg.getChainByDirection(direction)
	rawRules, err := sg.ipt.List(sg.table, chain)
	if err != nil {
		return nil, fmt.Errorf("列出规则失败: %v", err)
	}

	var rules []Rule
	for _, rawRule := range rawRules {
		trimmed := strings.TrimSpace(rawRule)
		if strings.HasPrefix(trimmed, "-P ") {
			continue
		}
		rule, err := parseRawRule(rawRule, direction)
		if err != nil {
			return nil, fmt.Errorf("解析规则失败: %v, 原始规则: %s", err, rawRule)
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func parseRawRule(rawRule string, direction Direction) (Rule, error) {
	var rule Rule
	rule.Direction = direction

	tokens, err := tokenizeRule(rawRule)
	if err != nil {
		return rule, err
	}

	for i := 0; i < len(tokens); i++ {
		switch tokens[i] {
		case "-p", "--protocol":
			if i+1 < len(tokens) {
				rule.Protocol = Protocol(tokens[i+1])
				i++
			}
		case "-s", "--source":
			if i+1 < len(tokens) {
				rule.SourceIP = tokens[i+1]
				i++
			}
		case "-d", "--destination":
			if i+1 < len(tokens) {
				rule.DestIP = tokens[i+1]
				i++
			}
		case "--dport", "--destination-port":
			if i+1 < len(tokens) {
				port, err := strconv.Atoi(tokens[i+1])
				if err != nil {
					return rule, fmt.Errorf("无效端口: %s", tokens[i+1])
				}
				rule.Port = port
				i++
			}
		case "-j", "--jump":
			if i+1 < len(tokens) {
				rule.Policy = Policy(strings.ToLower(tokens[i+1]))
				i++
			}
		case "--comment":
			if i+1 < len(tokens) {
				rule.Comment = tokens[i+1]
				i++
			}
		}
	}

	if rule.Protocol == "" {
		rule.Protocol = ALL
	}
	if rule.Policy == "" {
		rule.Policy = Drop
	}

	return rule, nil
}

func tokenizeRule(rawRule string) ([]string, error) {
	var tokens []string
	inQuotes := false
	currentToken := ""
	quoteChar := byte(0)

	for i := 0; i < len(rawRule); i++ {
		c := rawRule[i]

		if c == '"' || c == '\'' {
			if inQuotes && c == quoteChar {
				inQuotes = false
				tokens = append(tokens, currentToken)
				currentToken = ""
				quoteChar = 0
				for i+1 < len(rawRule) && rawRule[i+1] == ' ' {
					i++
				}
			} else if !inQuotes {
				inQuotes = true
				quoteChar = c
			} else {
				currentToken += string(c)
			}
			continue
		}

		if !inQuotes && c == ' ' {
			if currentToken != "" {
				tokens = append(tokens, currentToken)
				currentToken = ""
			}
			continue
		}

		currentToken += string(c)
	}

	if currentToken != "" {
		tokens = append(tokens, currentToken)
	}

	if len(tokens) >= 2 && (tokens[0] == "-A" || tokens[0] == "--append") {
		return tokens[2:], nil
	}

	return tokens, nil
}

func (sg *IPTablesSecurityGroup) ClearRules(direction Direction) error {
	chain := sg.getChainByDirection(direction)
	if err := sg.ipt.ClearChain(sg.table, chain); err != nil {
		return fmt.Errorf("清空规则失败: %v", err)
	}
	return nil
}

func (sg *IPTablesSecurityGroup) SetDefaultPolicy(direction Direction, policy Policy) error {
	chain := sg.getChainByDirection(direction)
	target := strings.ToUpper(string(policy))
	if err := sg.ipt.ChangePolicy(sg.table, chain, target); err != nil {
		return fmt.Errorf("设置默认策略失败: %v", err)
	}
	return nil
}
