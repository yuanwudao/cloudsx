//go:build linux || darwin || freebsd || openbsd
// +build linux darwin freebsd openbsd

package commands

import (
	"os"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

// RunInBackground 将程序转入后台运行（仅支持 Linux/macOS）
func RunInBackground() error {
	// 第一次 fork：创建子进程
	pid, err := syscall.ForkExec(os.Args[0], os.Args, &syscall.ProcAttr{
		Env:   os.Environ(),
		Files: []uintptr{os.Stdin.Fd(), os.Stdout.Fd(), os.Stderr.Fd()},
	})
	if err != nil {
		return err
	}

	// 父进程退出，子进程继续运行
	if pid > 0 {
		os.Exit(0)
	}

	// 设置新的会话和进程组，脱离终端控制
	_, err = syscall.Setsid()
	if err != nil {
		return err
	}

	// 第二次 fork：避免进程再次获取终端控制
	pid, err = syscall.ForkExec(os.Args[0], os.Args, &syscall.ProcAttr{
		Env:   os.Environ(),
		Files: []uintptr{os.Stdin.Fd(), os.Stdout.Fd(), os.Stderr.Fd()},
	})
	if err != nil {
		return err
	}

	if pid > 0 {
		os.Exit(0)
	}

	return nil
}

// 在初始化 Gin 时配置日志输出文件
func SetupLogger(isBackground bool) error {
    if !isBackground {
        return nil
    }

	today := time.Now()
	formattedDate := today.Format("20060102")
    logFile, err := os.OpenFile("/var/log/cloudsx-" + formattedDate + ".log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
    if err != nil {
        return err
    }

    gin.DefaultWriter = logFile
    gin.DefaultErrorWriter = logFile

    os.Stdout = logFile
    os.Stderr = logFile

    return nil
}
