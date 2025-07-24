package utils

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/coreos/go-iptables/iptables"
)

// 类型定义保持不变
type Protocol string
const (
	TCP  Protocol = "tcp"
	UDP  Protocol = "udp"
	ICMP Protocol = "icmp"
	ALL  Protocol = "all"
)

type Direction string
const (
	Inbound  Direction = "inbound"
	Outbound Direction = "outbound"
)

type Policy string
const (
	Accept Policy = "accept"
	Drop   Policy = "drop"
)

type Rule struct {
	Direction Direction
	Protocol  Protocol
	Port      int
	SourceIP  string
	DestIP    string
	Policy    Policy
	Comment   string
}

type IPTablesSecurityGroup struct {
	ipt     *iptables.IPTables
	version iptables.Protocol
	table   string // 表名，默认为filter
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

// AddRule 添加规则（参数传递正确）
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

// DeleteRule 删除规则（参数传递正确）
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

// ListRules 列出规则
func (sg *IPTablesSecurityGroup) ListRules(direction Direction) ([]string, error) {
	chain := sg.getChainByDirection(direction)
	rules, err := sg.ipt.List(sg.table, chain)
	if err != nil {
		return nil, fmt.Errorf("列出规则失败: %v", err)
	}
	return rules, nil
}

// ClearRules 清空规则
func (sg *IPTablesSecurityGroup) ClearRules(direction Direction) error {
	chain := sg.getChainByDirection(direction)
	if err := sg.ipt.ClearChain(sg.table, chain); err != nil {
		return fmt.Errorf("清空规则失败: %v", err)
	}
	return nil
}

// SetDefaultPolicy 设置链的默认策略
func (sg *IPTablesSecurityGroup) SetDefaultPolicy(direction Direction, policy Policy) error {
	chain := sg.getChainByDirection(direction)
	target := strings.ToUpper(string(policy))
	// 关键修复：将SetPolicy替换为ChangePolicy
	if err := sg.ipt.ChangePolicy(sg.table, chain, target); err != nil {
		return fmt.Errorf("设置默认策略失败: %v", err)
	}
	return nil
}
    