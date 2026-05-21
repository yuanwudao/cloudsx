//go:build !linux

package utils

import "fmt"

func DetectFirewall() FirewallBackend {
	return nil
}

func IsFirewallRunning() bool {
	return false
}

func StartFirewall() error {
	return fmt.Errorf("仅支持 Linux 系统")
}

func StopFirewall() error {
	return fmt.Errorf("仅支持 Linux 系统")
}
