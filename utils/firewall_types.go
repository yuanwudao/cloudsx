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
	Direction Direction `json:"direction"`
	Protocol  Protocol  `json:"protocol"`
	Port      int       `json:"port"`
	SourceIP  string    `json:"source_ip"`
	DestIP    string    `json:"dest_ip"`
	Policy    Policy    `json:"policy"`
	Comment   string    `json:"comment"`
}
