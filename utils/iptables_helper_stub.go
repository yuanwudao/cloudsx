//go:build !linux

package utils

import "fmt"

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

type IPTablesSecurityGroup struct{}

func NewIPTablesSecurityGroup(version string) (*IPTablesSecurityGroup, error) {
	return nil, fmt.Errorf("iptables 仅支持 Linux 系统")
}

func (sg *IPTablesSecurityGroup) AddRule(rule Rule) error {
	return fmt.Errorf("iptables 仅支持 Linux 系统")
}

func (sg *IPTablesSecurityGroup) DeleteRule(rule Rule) error {
	return fmt.Errorf("iptables 仅支持 Linux 系统")
}

func (sg *IPTablesSecurityGroup) ListRules(direction Direction) ([]Rule, error) {
	return nil, fmt.Errorf("iptables 仅支持 Linux 系统")
}

func (sg *IPTablesSecurityGroup) ClearRules(direction Direction) error {
	return fmt.Errorf("iptables 仅支持 Linux 系统")
}

func (sg *IPTablesSecurityGroup) SetDefaultPolicy(direction Direction, policy Policy) error {
	return fmt.Errorf("iptables 仅支持 Linux 系统")
}
