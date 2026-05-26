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
	"strings"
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
	idleTimeout         = 30 * time.Minute
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			return false
		}
		if !strings.HasPrefix(origin, "http://") && !strings.HasPrefix(origin, "https://") {
			return false
		}
		return true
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
	db        *gorm.DB
	userID    uint
	clientIP  string
	activity  chan struct{}
	started   bool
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
	defer atomic.AddInt64(&c.activeSessions, -1)
	if current > maxTerminalSessions {
		ctx.JSON(http.StatusServiceUnavailable, gin.H{"error": "终端会话数已达上限，请稍后再试"})
		return
	}

	wsConn, err := upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	uid, _ := utils.GetCurrentUID(ctx)
	clientIP := ctx.ClientIP()
	if uid > 0 && c.db != nil {
		go func() {
			utils.WriteAuditLog(c.db, ctx, "开启了 Web 终端")
		}()
	}

	cols := parseUint16Default(ctx.Query("cols"), defaultCols)
	rows := parseUint16Default(ctx.Query("rows"), defaultRows)

	shell := findShell()
	session := &TerminalSession{
		wsConn:   wsConn,
		done:     make(chan struct{}),
		db:       c.db,
		userID:   uid,
		clientIP: clientIP,
		activity: make(chan struct{}, 1),
	}

	session.cmd = exec.Command(shell)
	env := []string{"TERM=xterm-256color"}
	for _, e := range os.Environ() {
		if !strings.HasPrefix(e, "TERM=") {
			env = append(env, e)
		}
	}
	session.cmd.Env = env
	session.pty, err = pty.Start(session.cmd)
	if err != nil {
		session.writeLockedMessage(websocket.TextMessage, []byte(fmt.Sprintf("启动终端失败: %v\r\n", err)))
		session.Close()
		return
	}

	session.started = true
	_ = pty.Setsize(session.pty, &pty.Winsize{Cols: cols, Rows: rows})

	wsConn.SetReadLimit(maxMessageSize)
	wsConn.SetPongHandler(func(string) error {
		return wsConn.SetReadDeadline(time.Now().Add(pongWait))
	})
	wsConn.SetReadDeadline(time.Now().Add(pongWait))

	session.writeLockedMessage(websocket.TextMessage, []byte("\x1b[32m欢迎使用 Web 终端\x1b[0m\r\n"))

	go session.heartbeat()
	go session.idleWatcher()
	go session.ptyToWS()
	go session.wsToPty()

	<-session.done
}

func (s *TerminalSession) writeLockedMessage(msgType int, data []byte) error {
	s.writeMu.Lock()
	defer s.writeMu.Unlock()
	_ = s.wsConn.SetWriteDeadline(time.Now().Add(writeWait))
	return s.wsConn.WriteMessage(msgType, data)
}

func (s *TerminalSession) heartbeat() {
	ticker := time.NewTicker(heartbeatInterval)
	defer ticker.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-ticker.C:
			s.writeMu.Lock()
			err := s.wsConn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait))
			s.writeMu.Unlock()
			if err != nil {
				s.Close()
				return
			}
		}
	}
}

func (s *TerminalSession) idleWatcher() {
	timer := time.NewTimer(idleTimeout)
	defer timer.Stop()
	for {
		select {
		case <-s.done:
			return
		case <-s.activity:
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(idleTimeout)
		case <-timer.C:
			s.Close()
			return
		}
	}
}

func (s *TerminalSession) signalActivity() {
	select {
	case s.activity <- struct{}{}:
	default:
	}
}

func (s *TerminalSession) ptyToWS() {
	buf := make([]byte, maxMessageSize)
	for {
		n, readErr := s.pty.Read(buf)
		s.signalActivity()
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
		s.signalActivity()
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
		if s.started && s.userID > 0 && s.db != nil {
			models.WriteAuditLogEntry(s.db, s.userID, "关闭了 Web 终端", s.clientIP)
		}
		if s.pty != nil {
			_ = s.pty.Close()
		}
		if s.cmd != nil && s.cmd.Process != nil {
			_ = s.cmd.Process.Kill()
			_ = s.cmd.Wait()
		}
		s.writeMu.Lock()
		_ = s.wsConn.Close()
		s.writeMu.Unlock()
	})
}
