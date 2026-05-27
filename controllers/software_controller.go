package controllers

import (
	"net/http"
	"os/exec"
	"runtime"
	"strings"

	"github.com/gin-gonic/gin"
)

type SoftwareController struct{}

func NewSoftwareController() *SoftwareController {
	return &SoftwareController{}
}

type SoftwareInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Source  string `json:"source"`
}

func (sc *SoftwareController) ListSoftware(c *gin.Context) {
	software := detectInstalledSoftware()
	c.JSON(http.StatusOK, gin.H{"list": software, "os": runtime.GOOS, "arch": runtime.GOARCH})
}

func detectInstalledSoftware() []SoftwareInfo {
	var result []SoftwareInfo

	if runtime.GOOS == "linux" {
		if _, err := exec.LookPath("dpkg"); err == nil {
			result = append(result, parseDpkg()...)
		}
		if _, err := exec.LookPath("rpm"); err == nil {
			result = append(result, parseRpm()...)
		}
		if _, err := exec.LookPath("pacman"); err == nil {
			result = append(result, parsePacman()...)
		}
	}

	result = append(result, detectCommonBinaries()...)
	return result
}

func parseDpkg() []SoftwareInfo {
	out, err := exec.Command("dpkg-query", "-W", "-f=${Package}\t${Version}\n").Output()
	if err != nil {
		return nil
	}
	var result []SoftwareInfo
	for _, line := range strings.Split(string(out), "\n") {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 && parts[0] != "" {
			result = append(result, SoftwareInfo{Name: parts[0], Version: parts[1], Source: "dpkg"})
		}
	}
	return result
}

func parseRpm() []SoftwareInfo {
	out, err := exec.Command("rpm", "-qa", "--queryformat=%{NAME}\t%{VERSION}-%{RELEASE}\n").Output()
	if err != nil {
		return nil
	}
	var result []SoftwareInfo
	for _, line := range strings.Split(string(out), "\n") {
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 && parts[0] != "" {
			result = append(result, SoftwareInfo{Name: parts[0], Version: parts[1], Source: "rpm"})
		}
	}
	return result
}

func parsePacman() []SoftwareInfo {
	out, err := exec.Command("pacman", "-Q").Output()
	if err != nil {
		return nil
	}
	var result []SoftwareInfo
	for _, line := range strings.Split(string(out), "\n") {
		parts := strings.SplitN(line, " ", 2)
		if len(parts) == 2 && parts[0] != "" {
			result = append(result, SoftwareInfo{Name: parts[0], Version: parts[1], Source: "pacman"})
		}
	}
	return result
}

var commonBinaries = map[string]string{
	"docker": "Docker", "nginx": "Nginx", "httpd": "Apache", "apache2": "Apache",
	"mysqld": "MySQL", "mariadbd": "MariaDB", "postgres": "PostgreSQL",
	"redis-server": "Redis", "mongod": "MongoDB", "node": "Node.js", "npm": "npm",
	"python3": "Python 3", "python": "Python", "go": "Go", "java": "Java",
	"gcc": "GCC", "git": "Git", "php": "PHP", "ruby": "Ruby", "perl": "Perl",
	"sshd": "OpenSSH", "vsftpd": "vsftpd", "pure-ftpd": "Pure-FTPd", "proftpd": "ProFTPD",
	"certbot": "Certbot", "composer": "Composer", "pip3": "pip3", "pip": "pip",
}

func detectCommonBinaries() []SoftwareInfo {
	var result []SoftwareInfo
	seen := make(map[string]bool)

	for bin, displayName := range commonBinaries {
		path, err := exec.LookPath(bin)
		if err != nil {
			continue
		}
		if seen[displayName] {
			continue
		}
		seen[displayName] = true
		version := detectVersion(bin)
		result = append(result, SoftwareInfo{
			Name: displayName, Version: version, Source: path,
		})
	}
	return result
}

var versionFlags = map[string][]string{
	"docker": {"--version"}, "nginx": {"-v"}, "httpd": {"-v"}, "apache2": {"-v"},
	"node": {"--version"}, "npm": {"--version"}, "python3": {"--version"}, "python": {"--version"},
	"go": {"version"}, "java": {"-version"}, "gcc": {"--version"}, "git": {"--version"},
	"php": {"--version"}, "ruby": {"--version"}, "perl": {"--version"},
	"certbot": {"--version"}, "composer": {"--version"}, "pip3": {"--version"}, "pip": {"--version"},
	"redis-server": {"--version"}, "vsftpd": {"--version"}, "postgres": {"--version"},
	"mysqld": {"--version"}, "mariadbd": {"--version"},
}

func detectVersion(bin string) string {
	flags, ok := versionFlags[bin]
	if !ok {
		return "已安装"
	}
	cmd := exec.Command(bin, flags...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "已安装"
	}
	line := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	if line == "" {
		return "已安装"
	}
	return line
}
