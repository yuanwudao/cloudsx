//go:build linux

package utils

import (
	"fmt"
	"os/exec"
	"strings"
)

func DetectFirewall() FirewallBackend {
	// Priority 1: Check which firewall is actively running
	if exec.Command("systemctl", "is-active", "--quiet", "firewalld").Run() == nil {
		return NewFirewalldBackend()
	}
	if _, err := exec.LookPath("ufw"); err == nil {
		out, err := exec.Command("ufw", "status").Output()
		if err == nil && strings.Contains(string(out), "Status: active") {
			return NewUfwBackend()
		}
	}
	if isIptablesRunning() {
		sg, _ := NewIPTablesSecurityGroup("ipv4")
		if sg != nil {
			return sg
		}
	}

	// Priority 2: Check which firewall software is installed
	if _, err := exec.LookPath("firewall-cmd"); err == nil {
		return NewFirewalldBackend()
	}
	if _, err := exec.LookPath("ufw"); err == nil {
		return NewUfwBackend()
	}
	if _, err := exec.LookPath("iptables"); err == nil {
		sg, _ := NewIPTablesSecurityGroup("ipv4")
		if sg != nil {
			return sg
		}
	}

	return nil
}

func IsFirewallRunning() bool {
	if exec.Command("systemctl", "is-active", "--quiet", "firewalld").Run() == nil {
		return true
	}
	if _, err := exec.LookPath("ufw"); err == nil {
		out, err := exec.Command("ufw", "status").Output()
		if err == nil {
			return strings.Contains(string(out), "Status: active")
		}
	}
	if isIptablesRunning() {
		return true
	}
	return false
}

func StartFirewall() error {
	if _, err := exec.LookPath("firewall-cmd"); err == nil {
		exec.Command("systemctl", "start", "firewalld").Run()
		exec.Command("systemctl", "enable", "firewalld").Run()
		return nil
	}
	if _, err := exec.LookPath("ufw"); err == nil {
		return exec.Command("ufw", "--force", "enable").Run()
	}
	if _, err := exec.LookPath("iptables"); err == nil {
		return startIptables()
	}
	return fmt.Errorf("未找到可用的防火墙")
}

func StopFirewall() error {
	if _, err := exec.LookPath("firewall-cmd"); err == nil {
		exec.Command("systemctl", "stop", "firewalld").Run()
		return nil
	}
	if _, err := exec.LookPath("ufw"); err == nil {
		return exec.Command("ufw", "--force", "disable").Run()
	}
	if _, err := exec.LookPath("iptables"); err == nil {
		return stopIptables()
	}
	return fmt.Errorf("未找到可用的防火墙")
}

func startIptables() error {
	exec.Command("sh", "-c", "iptables -A INPUT -m conntrack --ctstate ESTABLISHED,RELATED -j ACCEPT").Run()
	exec.Command("sh", "-c", "iptables -A INPUT -i lo -j ACCEPT").Run()
	exec.Command("sh", "-c", "iptables -P INPUT ACCEPT").Run()
	exec.Command("sh", "-c", "iptables -P FORWARD ACCEPT").Run()
	exec.Command("sh", "-c", "iptables -P OUTPUT ACCEPT").Run()

	out, _ := exec.Command("sh", "-c", ". /etc/os-release && echo $ID").Output()
	distro := strings.TrimSpace(string(out))

	switch distro {
	case "centos", "rhel", "fedora":
		exec.Command("sh", "-c", "iptables-save > /etc/sysconfig/iptables").Run()
		exec.Command("systemctl", "start", "iptables").Run()
		exec.Command("systemctl", "enable", "iptables").Run()
	case "ubuntu", "debian":
		exec.Command("sh", "-c", "mkdir -p /etc/iptables && iptables-save > /etc/iptables/rules.v4").Run()
		exec.Command("systemctl", "start", "netfilter-persistent").Run()
		exec.Command("systemctl", "enable", "netfilter-persistent").Run()
	}
	return nil
}

func stopIptables() error {
	exec.Command("iptables", "-F").Run()
	exec.Command("iptables", "-X").Run()
	exec.Command("sh", "-c", "iptables -t nat -F").Run()
	exec.Command("sh", "-c", "iptables -t mangle -F").Run()
	exec.Command("sh", "-c", "iptables -P INPUT ACCEPT").Run()
	exec.Command("sh", "-c", "iptables -P FORWARD ACCEPT").Run()
	exec.Command("sh", "-c", "iptables -P OUTPUT ACCEPT").Run()

	out, _ := exec.Command("sh", "-c", ". /etc/os-release && echo $ID").Output()
	distro := strings.TrimSpace(string(out))

	switch distro {
	case "centos", "rhel", "fedora":
		exec.Command("sh", "-c", "iptables-save > /etc/sysconfig/iptables").Run()
		exec.Command("systemctl", "stop", "iptables").Run()
	case "ubuntu", "debian":
		exec.Command("sh", "-c", "mkdir -p /etc/iptables && iptables-save > /etc/iptables/rules.v4").Run()
		exec.Command("systemctl", "stop", "netfilter-persistent").Run()
	}
	return nil
}
