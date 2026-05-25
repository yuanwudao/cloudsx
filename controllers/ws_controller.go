//go:build linux

package controllers

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/creack/pty"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"gorm.io/gorm"

	"github.com/nabin13862715183/cloudsx/models"
	"github.com/nabin13862715183/cloudsx/utils"
)

const (
	maxTerminalSessions = 10
	heartbeatInterval   = 30 * time.Second
	pongWait            = 60 * time.Second
	writeWait           = 10 * time.Second
	maxMessageSize      = 32768
	defaultCols         = 120
	defaultRows         = 40
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return false
		}
		host := r.Host
		for _, scheme := range []string{"http", "https"} {
			if origin == scheme + "://" + host {
				return true
			}
		}
		return false
	},
}

type terminalMessage struct {
	Type string `json:"type"`
	Cols uint16 `json:"cols"`
	Rows uint16 `json:"rows"`
}

type TerminalSession struct {
	wsConn    *websocket.Conn
	pty       *os.File
	cmd       *exec.Cmd
	done      chan struct{}
	closeOnce sync.Once
	writeMu   sync.Mutex
}

type WSController struct {
	db             *gorm.DB
	activeSessions int64
}

func NewWSController(db *gorm.DB) *WSController {
	return &WSController{db: db}
}

func (c *WSController) Status(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"available":       true,
		"os":              "linux",
		"active_sessions": atomic.LoadInt64(&c.activeSessions),
		"max_sessions":    maxTerminalSessions,
	})
}

func findShell() string {
	for _, shell := range []string{"/bin/bash", "/usr/bin/bash", "/bin/sh"} {
		if _, err := os.Stat(shell); err == nil {
			return shell
		}
	}
	return "/bin/sh"
}

func parseUint16Default(s string, def uint16) uint16 {
	v, err := strconv.ParseUint(s, 10, 16)
	if err != nil || v == 0 {
		return def
	}
	return uint16(v)
}

func (c *WSController) HandleTerminalWS(ctx *gin.Context) {
	current := atomic.AddInt64(&c.activeSessions, 1)
	if current > maxTerminalSessions {
		atomic.AddInt64(&c.activeSessions, -1)
		ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": "终端会话数已达上限，请稍后再试"})
		return
	}
	defer atomic.AddInt64(&c.activeSessions, -1)

	wsConn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	uid, _ := utils.GetCurrentUID(ctx)
	if uid > 0 && c.db != nil {
		go func() {
			if err := models.CreateLogAdmin(c.db, uid, "开启了 Web 终端"); err != nil {
				log.Printf("记录终端日志失败: %v", err)
			}
		}()
	}

	cols := parseUint16Default(ctx.Query("cols"), defaultCols)
	rows := parseUint16Default(ctx.Query("rows"), defaultRows)

	shell := findShell()
	session := &TerminalSession{
		wsConn: wsConn,
		done:   make(chan struct{}),
	}

	session.cmd = exec.Command(shell)
	session.pty, err = pty.Start(session.cmd)
	if err != nil {
		session.writeLockedMessage(websocket.TextMessage, []byte(fmt.Sprintf("启动终端失败: %v\r\n", err)))
		session.Close()
		return
	}

	_ = pty.Setsize(session.pty, &pty.Winsize{Cols: cols, Rows: rows})

	wsConn.SetReadLimit(maxMessageSize)
	wsConn.SetPongHandler(func(string) error {
		return wsConn.SetReadDeadline(time.Now().Add(pongWait))
	})
	wsConn.SetReadDeadline(time.Now().Add(pongWait))

	session.writeLockedMessage(websocket.TextMessage, []byte("\x1b[32m欢迎使用 Web 终端\x1b[0m\r\n"))

	go session.heartbeat()
	go session.ptyToWS()
	go session.wsToPty()

	<-session.done
}

func (s *TerminalSession) writeLockedMessage(msgType int, data []byte) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	return s.wsConn.WriteMessage(msgType, data)
}

func (s *TerminalSession) heartbeat() {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.writeMu.Lock()
			err := s.wsConn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait))
			s.writeMu.Unlock()
			if err != nil {
				s.Close()
				return
			}
		case <-s.done:
			return
		}
	}
}

func (s *TerminalSession) ptyToWS() {
	buf := make([]byte, 4096)
	for {
		n, readErr := s.pty.Read(buf)
		if n > 0 {
			s.writeMu.Lock()
			writeErr := s.wsConn.WriteMessage(websocket.BinaryMessage, buf[:n])
			s.writeMu.Unlock()
			if writeErr != nil {
				break
			}
		}
		if readErr != nil {
			break
		}
	}
	s.Close()
}

func (s *TerminalSession) wsToPty() {
	for {
		messageType, p, err := s.wsConn.ReadMessage()
		if err != nil {
			break
		}

		if messageType == websocket.TextMessage {
			var msg terminalMessage
			if json.Unmarshal(p, &msg) == nil && msg.Type == "resize" {
				if msg.Cols > 0 && msg.Rows > 0 {
					_ = pty.Setsize(s.pty, &pty.Winsize{Cols: msg.Cols, Rows: msg.Rows})
				}
				continue
			}
		}

		if _, writeErr := s.pty.Write(p); writeErr != nil {
			break
		}
	}
	s.Close()
}

func (s *TerminalSession) Close() {
	s.closeOnce.Do(func() {
		close(s.done)
		if s.pty != nil {
			_ = s.pty.Close()
		}
		if s.cmd != nil && s.cmd.Process != nil {
			_ = s.cmd.Process.Kill()
			_ = s.cmd.Wait()
		}
		_ = s.wsConn.Close()
	})
}
