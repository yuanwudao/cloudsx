package commands

import (
	"bufio"
	// "bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/nabin13862715183/cloudsx/utils"
)

// 发行版类型
type Distro string

const (
	CentOS   Distro = "centos"
	Ubuntu   Distro = "ubuntu"
	Debian   Distro = "debian"
	Fedora   Distro = "fedora"
	OpenSUSE Distro = "opensuse"
	Unknown  Distro = "unknown"
)

// SELinux状态
type SELinuxStatus string

const (
	SELinuxEnforcing   SELinuxStatus = "enforcing"
	SELinuxPermissive  SELinuxStatus = "permissive"
	SELinuxDisabled    SELinuxStatus = "disabled"
	SELinuxNotInstalled SELinuxStatus = "not_installed"
	SELinuxUnknown     SELinuxStatus = "unknown"
)

func CheckInstall() {
	// 检查是否以root权限运行
	if os.Geteuid() != 0 {
		utils.PrintRed("错误：此程序需要以root权限运行，请使用sudo")
		os.Exit(1)
	}

	// 获取发行版信息
	distro, err := getDistro()
	if err != nil {
		utils.PrintRed("获取发行版信息失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("检测到操作系统: %s\n", distro)

	if distro == Unknown {
		utils.PrintRed("不支持的Linux发行版，目前支持: CentOS, Ubuntu, Debian, Fedora, openSUSE")
		os.Exit(1)
	}

	// 处理SELinux（如果系统使用）
	if err := handleSELinux(distro); err != nil {
		utils.PrintRed("处理SELinux失败: %v\n", err)
		os.Exit(1)
	}

	// 安装iptables
	if err := installIptables(distro); err != nil {
		utils.PrintRed("安装iptables失败: %v\n", err)
		os.Exit(1)
	}

	// 安装Docker
	if err := installDocker(distro); err != nil {
		utils.PrintRed("安装Docker失败: %v\n", err)
		os.Exit(1)
	}

	// 安装Docker Compose
	if err := installDockerCompose(distro); err != nil {
		utils.PrintRed("安装Docker Compose失败: %v\n", err)
		os.Exit(1)
	}

	utils.PrintGreen("\n所有组件安装完成！")
	utils.PrintGreen("建议重启系统以确保所有设置生效")

	// 询问用户是否现在重启
	if askReboot() {
		if err := rebootSystem(); err != nil {
			utils.PrintRed("重启系统失败: %v\n", err)
			os.Exit(1)
		}
	} else {
		utils.PrintYellow("请稍后手动重启系统以应用所有设置")
	}
}

// 获取Linux发行版
func getDistro() (Distro, error) {
	if _, err := os.Stat("/etc/os-release"); err == nil {
		cmd := exec.Command("cat", "/etc/os-release")
		output, err := cmd.CombinedOutput()
		if err != nil {
			return Unknown, fmt.Errorf("读取发行版信息失败: %v", err)
		}

		outputStr := string(output)
		switch {
		case strings.Contains(outputStr, "CentOS"):
			return CentOS, nil
		case strings.Contains(outputStr, "Ubuntu"):
			return Ubuntu, nil
		case strings.Contains(outputStr, "Debian"):
			return Debian, nil
		case strings.Contains(outputStr, "Fedora"):
			return Fedora, nil
		case strings.Contains(outputStr, "openSUSE"):
			return OpenSUSE, nil
		default:
			return Unknown, nil
		}
	}

	return Unknown, fmt.Errorf("无法读取发行版信息")
}

// 处理SELinux
func handleSELinux(distro Distro) error {
	// Debian/Ubuntu通常使用AppArmor而非SELinux，跳过检查
	if distro == Debian || distro == Ubuntu {
		utils.PrintYellow("Debian/Ubuntu系统，通常不使用SELinux，跳过检查")
		return nil
	}

	status, err := getSELinuxStatus()
	if err != nil {
		return fmt.Errorf("获取SELinux状态失败: %v", err)
	}

	utils.PrintWhite("当前SELinux状态: %s\n", status)

	if status == SELinuxEnforcing || status == SELinuxPermissive {
		utils.PrintYellow("需要关闭SELinux...")

		// 临时关闭
		if err := setSELinuxPermissive(); err != nil {
			return fmt.Errorf("临时关闭SELinux失败: %v", err)
		}

		// 永久关闭
		if err := disableSELinuxPermanently(distro); err != nil {
			return fmt.Errorf("永久关闭SELinux失败: %v", err)
		}

		fmt.Println("SELinux已成功关闭，需要重启系统才能完全生效")
		return nil
	} else if status == SELinuxNotInstalled {
		utils.PrintYellow("系统未安装SELinux，无需操作")
	} else {
		utils.PrintYellow("SELinux已处于关闭状态，无需操作")
	}
	return nil
}

// 获取SELinux状态
func getSELinuxStatus() (SELinuxStatus, error) {
	// 检查getenforce命令是否存在
	if !hasCommand("getenforce") {
		return SELinuxNotInstalled, nil
	}

	cmd := exec.Command("getenforce")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return SELinuxUnknown, fmt.Errorf("执行getenforce失败: %v", err)
	}

	status := strings.TrimSpace(string(output))
	switch strings.ToLower(status) {
	case "enforcing":
		return SELinuxEnforcing, nil
	case "permissive":
		return SELinuxPermissive, nil
	case "disabled":
		return SELinuxDisabled, nil
	default:
		return SELinuxUnknown, nil
	}
}

// 临时将SELinux设置为Permissive模式
func setSELinuxPermissive() error {
	cmd := exec.Command("setenforce", "0")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("执行setenforce 0失败: %v, 输出: %s", err, output)
	}
	return nil
}

// 永久关闭SELinux
func disableSELinuxPermanently(distro Distro) error {
	var configFile string
	
	// openSUSE的SELinux配置文件位置不同
	if distro == OpenSUSE {
		configFile = "/etc/sysconfig/selinux"
	} else {
		configFile = "/etc/selinux/config"
	}
	
	// 检查配置文件是否存在
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		return fmt.Errorf("SELinux配置文件不存在: %s", configFile)
	}

	// 修改配置文件
	cmd := exec.Command("sed", "-i", "s/^SELINUX=enforcing/SELINUX=disabled/", configFile)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("修改selinux配置文件失败: %v, 输出: %s", err, output)
	}

	// 处理可能的permissive情况
	cmd = exec.Command("sed", "-i", "s/^SELINUX=permissive/SELINUX=disabled/", configFile)
	_, err = cmd.CombinedOutput()
	// 这里不返回错误，因为文件可能没有permissive行

	return nil
}

// 安装iptables
func installIptables(distro Distro) error {
	// 检查是否已安装
	if isInstalled("iptables") {
		fmt.Println("iptables已安装")
		return startIptablesService(distro)
	}

	utils.PrintWhite("开始安装iptables...")
	var installCmd *exec.Cmd

	switch distro {
	case CentOS, Fedora:
		if hasCommand("dnf") {
			installCmd = exec.Command("dnf", "install", "-y", "iptables", "iptables-services")
		} else {
			installCmd = exec.Command("yum", "install", "-y", "iptables", "iptables-services")
		}
	case Ubuntu, Debian:
		// 先更新包列表
		updateCmd := exec.Command("apt", "update", "-qq")
		if output, err := updateCmd.CombinedOutput(); err != nil {
			return fmt.Errorf("更新包列表失败: %v, 输出: %s", err, output)
		}
		installCmd = exec.Command("apt", "install", "-y", "iptables", "iptables-persistent")
	case OpenSUSE:
		installCmd = exec.Command("zypper", "install", "-y", "iptables", "iptables-services")
	default:
		return fmt.Errorf("不支持的发行版: %s", distro)
	}

	output, err := installCmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("安装iptables失败: %v, 输出: %s", err, output)
	}

	utils.PrintYellow("iptables安装成功")
	return startIptablesService(distro)
}

// 启动iptables服务
func startIptablesService(distro Distro) error {
	utils.PrintWhite("启动iptables服务...")
	var startCmd, enableCmd *exec.Cmd

	switch distro {
	case CentOS, Fedora:
		startCmd = exec.Command("systemctl", "start", "iptables")
		enableCmd = exec.Command("systemctl", "enable", "iptables")
	case Ubuntu, Debian:
		startCmd = exec.Command("systemctl", "start", "netfilter-persistent")
		enableCmd = exec.Command("systemctl", "enable", "netfilter-persistent")
	case OpenSUSE:
		startCmd = exec.Command("systemctl", "start", "iptables")
		enableCmd = exec.Command("systemctl", "enable", "iptables")
	default:
		return fmt.Errorf("不支持的发行版: %s", distro)
	}

	if output, err := startCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("启动iptables服务失败: %v, 输出: %s", err, output)
	}

	if output, err := enableCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("设置iptables开机启动失败: %v, 输出: %s", err, output)
	}

	utils.PrintYellow("iptables服务启动并设置开机自启成功")
	return nil
}

// 安装Docker
func installDocker(distro Distro) error {
	// 检查是否已安装
	if isInstalled("docker") {
		utils.PrintYellow("Docker已安装")
		return startDockerService()
	}

	utils.PrintWhite("开始安装Docker...")

	// 先卸载旧版本
	removeOldDocker(distro)

	// 安装依赖
	if err := installDockerDependencies(distro); err != nil {
		return fmt.Errorf("安装Docker依赖失败: %v", err)
	}

	// 添加Docker源
	if err := addDockerRepository(distro); err != nil {
		return fmt.Errorf("添加Docker源失败: %v", err)
	}

	// 安装Docker
	if err := installDockerPackages(distro); err != nil {
		return fmt.Errorf("安装Docker包失败: %v", err)
	}

	utils.PrintYellow("Docker安装成功")
	return startDockerService()
}

// 卸载旧版本Docker
func removeOldDocker(distro Distro) {
	utils.PrintWhite("卸载旧版本Docker（如果存在）...")
	var removeCmd *exec.Cmd

	switch distro {
	case CentOS, Fedora:
		removeCmd = exec.Command("yum", "remove", "-y", "docker", "docker-client", "docker-client-latest",
			"docker-common", "docker-latest", "docker-latest-logrotate", "docker-logrotate", "docker-engine")
	case Ubuntu, Debian:
		removeCmd = exec.Command("apt", "remove", "-y", "docker.io", "docker-doc", "docker-compose",
			"podman-docker", "containerd", "runc")
	case OpenSUSE:
		removeCmd = exec.Command("zypper", "remove", "-y", "docker", "docker-client", "docker-engine")
	}

	if removeCmd != nil {
		output, err := removeCmd.CombinedOutput()
		if err != nil {
			// 输出警告信息（非致命错误，不中断流程）
			utils.PrintBlue("卸载旧版本Docker时出现警告: %v, 输出: %s\n", err, output)
		}
	}
}

// 安装Docker依赖
func installDockerDependencies(distro Distro) error {
	var depsCmd *exec.Cmd

	switch distro {
	case CentOS:
		depsCmd = exec.Command("yum", "install", "-y", "yum-utils", "device-mapper-persistent-data", "lvm2")
	case Fedora:
		depsCmd = exec.Command("dnf", "install", "-y", "dnf-plugins-core", "device-mapper-persistent-data", "lvm2")
	case Ubuntu, Debian:
		depsCmd = exec.Command("apt", "install", "-y", "ca-certificates", "curl", "gnupg", "lsb-release")
	case OpenSUSE:
		depsCmd = exec.Command("zypper", "install", "-y", "ca-certificates", "curl", "device-mapper-persistent-data", "lvm2")
	}

	output, err := depsCmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("命令执行失败: %v, 输出: %s", err, output)
	}
	return nil
}

// 添加Docker仓库
func addDockerRepository(distro Distro) error {
	var repoCmd *exec.Cmd

	switch distro {
	case CentOS, Fedora:
		repoCmd = exec.Command("yum-config-manager", "--add-repo", "https://download.docker.com/linux/centos/docker-ce.repo")
	case Ubuntu, Debian:
		// 添加Docker GPG密钥
		if err := addDockerGPGKey(); err != nil {
			return err
		}
		
		// 添加仓库
		var distName string
		if distro == Ubuntu {
			distName = "ubuntu"
		} else {
			distName = "debian"
		}
		
		repoStr := fmt.Sprintf(`echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/%s $(lsb_release -cs) stable" | tee /etc/apt/sources.list.d/docker.list > /dev/null`, distName)
		repoCmd = exec.Command("bash", "-c", repoStr)
	case OpenSUSE:
		repoCmd = exec.Command("zypper", "addrepo", "--refresh", "https://download.docker.com/linux/opensuse/docker-ce.repo")
	}

	output, err := repoCmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("命令执行失败: %v, 输出: %s", err, output)
	}
	return nil
}

// 添加Docker GPG密钥（适用于Debian/Ubuntu）
func addDockerGPGKey() error {
	mkdirCmd := exec.Command("mkdir", "-p", "/etc/apt/keyrings")
	if output, err := mkdirCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("创建密钥目录失败: %v, 输出: %s", err, output)
	}

	curlCmd := exec.Command("curl", "-fsSL", "https://download.docker.com/linux/ubuntu/gpg", "-o", "/etc/apt/keyrings/docker.asc")
	if output, err := curlCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("下载Docker GPG密钥失败: %v, 输出: %s", err, output)
	}

	chmodCmd := exec.Command("chmod", "a+r", "/etc/apt/keyrings/docker.asc")
	if output, err := chmodCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("设置密钥权限失败: %v, 输出: %s", err, output)
	}
	
	return nil
}

// 安装Docker包
func installDockerPackages(distro Distro) error {
	var installCmd *exec.Cmd

	switch distro {
	case CentOS:
		if hasCommand("dnf") {
			installCmd = exec.Command("dnf", "install", "-y", "docker-ce", "docker-ce-cli", "containerd.io", "docker-compose-plugin")
		} else {
			installCmd = exec.Command("yum", "install", "-y", "docker-ce", "docker-ce-cli", "containerd.io", "docker-compose-plugin")
		}
	case Fedora:
		installCmd = exec.Command("dnf", "install", "-y", "docker-ce", "docker-ce-cli", "containerd.io", "docker-compose-plugin")
	case Ubuntu, Debian:
		updateCmd := exec.Command("apt", "update", "-qq")
		if output, err := updateCmd.CombinedOutput(); err != nil {
			return fmt.Errorf("更新包列表失败: %v, 输出: %s", err, output)
		}
		installCmd = exec.Command("apt", "install", "-y", "docker-ce", "docker-ce-cli", "containerd.io", "docker-compose-plugin")
	case OpenSUSE:
		installCmd = exec.Command("zypper", "install", "-y", "docker-ce", "docker-ce-cli", "containerd.io", "docker-compose-plugin")
	}

	output, err := installCmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("命令执行失败: %v, 输出: %s", err, output)
	}
	return nil
}

// 启动Docker服务
func startDockerService() error {
	utils.PrintWhite("启动Docker服务...")

	startCmd := exec.Command("systemctl", "start", "docker")
	if output, err := startCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("启动Docker服务失败: %v, 输出: %s", err, output)
	}

	enableCmd := exec.Command("systemctl", "enable", "docker")
	if output, err := enableCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("设置Docker开机启动失败: %v, 输出: %s", err, output)
	}

	utils.PrintYellow("Docker服务启动并设置开机自启成功")
	return nil
}

// 安装Docker Compose
func installDockerCompose(distro Distro) error {
	// 检查是否已安装
	if isInstalled("docker-compose") || hasDockerComposePlugin() {
		fmt.Println("Docker Compose已安装")
		return nil
	}

	fmt.Println("开始安装Docker Compose...")

	// 最新稳定版本
	composeVersion := "v2.24.6"
	
	// 创建安装目录
	mkdirCmd := exec.Command("mkdir", "-p", "/usr/local/lib/docker/cli-plugins")
	if output, err := mkdirCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("创建安装目录失败: %v, 输出: %s", err, output)
	}

	// 下载并安装Docker Compose
	url := fmt.Sprintf("https://github.com/docker/compose/releases/download/%s/docker-compose-linux-x86_64", composeVersion)
	installCmd := exec.Command("curl", "-SL", url, "-o", "/usr/local/lib/docker/cli-plugins/docker-compose")
	if output, err := installCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("下载Docker Compose失败: %v, 输出: %s", err, output)
	}

	// 设置执行权限
	chmodCmd := exec.Command("chmod", "+x", "/usr/local/lib/docker/cli-plugins/docker-compose")
	if output, err := chmodCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("设置Docker Compose权限失败: %v, 输出: %s", err, output)
	}

	fmt.Println("Docker Compose安装成功")
	return nil
}

// 检查Docker Compose插件是否已安装
func hasDockerComposePlugin() bool {
	cmd := exec.Command("docker", "compose", "version")
	if err := cmd.Run(); err == nil {
		return true
	}
	return false
}

// 检查命令是否存在
func hasCommand(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

// 检查软件是否已安装
func isInstalled(pkg string) bool {
	cmd := exec.Command("which", pkg)
	return cmd.Run() == nil
}

// 询问用户是否重启
func askReboot() bool {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("是否现在重启系统? (y/N): ")
	input, _ := reader.ReadString('\n')
	input = strings.TrimSpace(strings.ToLower(input))
	return input == "y" || input == "yes"
}

// 重启系统
func rebootSystem() error {
	fmt.Println("系统需要重启以应用所有设置...")
	fmt.Println("5秒后将自动重启系统（按Ctrl+C取消）...")

	// 等待5秒
	time.Sleep(5 * time.Second)

	cmd := exec.Command("reboot")
	return cmd.Run()
}
