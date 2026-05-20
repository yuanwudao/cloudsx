package controllers

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"sync"

	"github.com/creack/pty"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type TerminalSession struct {
	wsConn    *websocket.Conn
	pty       *os.File
	cmd       *exec.Cmd
	resizeCh  chan os.Signal
	done      chan struct{}
	closeOnce sync.Once
}

func NewWSController() *WSController {
	return &WSController{}
}

type WSController struct{}

func (c *WSController) Status(ctx *gin.Context) {
	available := runtime.GOOS == "linux"
	ctx.JSON(http.StatusOK, gin.H{
		"available": available,
		"os":        runtime.GOOS,
	})
}

func (c *WSController) HandleTerminalWS(ctx *gin.Context) {
	wsConn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer wsConn.Close()

	session := &TerminalSession{
		wsConn:   wsConn,
		resizeCh: make(chan os.Signal, 1),
		done:     make(chan struct{}),
	}

	session.cmd = exec.Command("/bin/bash")
	session.pty, err = pty.Start(session.cmd)
	if err != nil {
		wsConn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("启动终端失败: %v\r\n", err)))
		return
	}
	defer session.Close()

	wsConn.WriteMessage(websocket.TextMessage, []byte("\x1b[32m欢迎使用 Web 终端\x1b[0m\r\n"))

	go session.ptyToWS()
	go session.wsToPty()

	<-session.done
}

// 从 PTY 读取数据并发送到 WebSocket
func (s *TerminalSession) ptyToWS() {
	buf := make([]byte, 4096)
	for {
		n, err := s.pty.Read(buf)
		if n > 0 {
			err := s.wsConn.WriteMessage(websocket.BinaryMessage, buf[:n])
			if err != nil {
				log.Printf("WebSocket 写入错误: %v", err)
				break
			}
		}
		if err != nil {
			log.Printf("PTY 读取错误: %v", err)
			break
		}
	}
	s.Close()
}

// 从 WebSocket 读取数据并发送到 PTY
func (s *TerminalSession) wsToPty() {
	for {
		messageType, p, err := s.wsConn.ReadMessage()
		if err != nil {
			log.Printf("WebSocket 读取错误: %v", err)
			break
		}

		if messageType == websocket.BinaryMessage {
			_, err := s.pty.Write(p)
			if err != nil {
				log.Printf("PTY 写入错误: %v", err)
				break
			}
		} else if messageType == websocket.TextMessage {
			_, err := s.pty.Write([]byte(p))
			if err != nil {
				log.Printf("PTY 写入错误: %v", err)
				break
			}
		}
	}
	s.Close()
}

// 关闭会话资源
func (s *TerminalSession) Close() {
	s.closeOnce.Do(func() {
		close(s.done)
		if s.pty != nil {
			s.pty.Close()
		}
		if s.cmd != nil && s.cmd.Process != nil {
			s.cmd.Process.Kill()
			s.cmd.Wait()
		}
	})
}
