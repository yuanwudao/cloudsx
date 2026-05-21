package utils

type FirewallBackend interface {
	AddRule(rule Rule) error
	DeleteRule(rule Rule) error
	ListRules(direction Direction) ([]Rule, error)
	ClearRules(direction Direction) error
	SetDefaultPolicy(direction Direction, policy Policy) error
	Name() string
}
