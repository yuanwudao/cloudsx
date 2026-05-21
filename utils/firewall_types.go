package utils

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
