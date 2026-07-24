package handler

import (
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"

	dbpkg "slurm-web/server/internal/repository"
	"slurm-web/server/internal/middleware"
	"slurm-web/server/internal/model"

	"github.com/creack/pty"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"golang.org/x/crypto/ssh"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type TerminalHandler struct{}

func NewTerminalHandler() *TerminalHandler {
	return &TerminalHandler{}
}

type termSize struct {
	Cols int `json:"cols"`
	Rows int `json:"rows"`
}

// HandleWS handles WebSocket terminal with per-user SSH config
func (h *TerminalHandler) HandleWS(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("ws upgrade error: %v", err)
		return
	}
	defer conn.Close()

	userID := middleware.GetUserID(c)
	username := middleware.GetUsername(c)
	if userID == 0 {
		conn.WriteMessage(websocket.TextMessage, []byte("unauthorized\r\n"))
		return
	}

	// Load user's terminal config
	var cfg model.TerminalConfig
	if err := dbpkg.DB.Where("user_id = ?", userID).First(&cfg).Error; err != nil || cfg.Host == "" || cfg.Username == "" {
		h.serveLocalPTY(conn, username)
		return
	}

	h.serveSSH(conn, &cfg)
}

// serveSSH connects via crypto/ssh using user's stored credentials
func (h *TerminalHandler) serveSSH(conn *websocket.Conn, cfg *model.TerminalConfig) {
	addr := net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port))
	conn.WriteMessage(websocket.TextMessage,
		[]byte("\r\n正在连接 "+addr+" 用户 "+cfg.Username+"...\r\n"))

	authMethods := []ssh.AuthMethod{}
	if cfg.Password != "" {
		authMethods = append(authMethods, ssh.Password(cfg.Password))
	}
	// Also try keyboard-interactive (some SSH servers require it)
	authMethods = append(authMethods, ssh.KeyboardInteractive(func(user, instruction string, questions []string, echos []bool) ([]string, error) {
		answers := make([]string, len(questions))
		for i := range questions {
			answers[i] = cfg.Password
		}
		return answers, nil
	}))

	sshConfig := &ssh.ClientConfig{
		User:            cfg.Username,
		Auth:            authMethods,
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         10 * time.Second,
	}
	client, err := ssh.Dial("tcp", addr, sshConfig)
	if err != nil {
		conn.WriteMessage(websocket.TextMessage,
			[]byte("\r\nSSH connection failed: "+err.Error()+"\r\n"))
		return
	}
	defer client.Close()

	conn.WriteMessage(websocket.TextMessage,
		[]byte("Connected to "+addr+" as "+cfg.Username+"\r\n\r\n"))

	session, err := client.NewSession()
	if err != nil {
		conn.WriteMessage(websocket.TextMessage,
			[]byte("SSH session error: "+err.Error()+"\r\n"))
		return
	}
	defer session.Close()

	modes := ssh.TerminalModes{
		ssh.ECHO:          1,
		ssh.TTY_OP_ISPEED: 14400,
		ssh.TTY_OP_OSPEED: 14400,
	}
	if err := session.RequestPty("xterm-256color", 24, 80, modes); err != nil {
		conn.WriteMessage(websocket.TextMessage,
			[]byte("PTY request failed: "+err.Error()+"\r\n"))
		return
	}

	stdinPipe, err := session.StdinPipe()
	if err != nil {
		return
	}
	stdoutPipe, err := session.StdoutPipe()
	if err != nil {
		return
	}
	stderrPipe, err := session.StderrPipe()
	if err != nil {
		return
	}

	if err := session.Shell(); err != nil {
		conn.WriteMessage(websocket.TextMessage,
			[]byte("shell error: "+err.Error()+"\r\n"))
		return
	}

	var wg sync.WaitGroup
	wg.Add(3)

	// stdout → WS
	go func() {
		defer wg.Done()
		io.Copy(&wsWriter{conn}, stdoutPipe)
	}()
	// stderr → WS
	go func() {
		defer wg.Done()
		io.Copy(&wsWriter{conn}, stderrPipe)
	}()
	// WS → stdin
	go func() {
		defer wg.Done()
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var sz termSize
			if json.Unmarshal(data, &sz) == nil && sz.Cols > 0 && sz.Rows > 0 {
				session.WindowChange(sz.Rows, sz.Cols)
				continue
			}
			stdinPipe.Write(data)
		}
	}()

	wg.Wait()
}

// serveLocalPTY runs bash locally as fallback
func (h *TerminalHandler) serveLocalPTY(conn *websocket.Conn, username string) {
	conn.WriteMessage(websocket.TextMessage,
		[]byte("\r\n\x1b[1;33m=== Slurm-Web Terminal (本地模式) ===\x1b[0m\r\n"))
	conn.WriteMessage(websocket.TextMessage,
		[]byte("\x1b[90m提示: 在\"个人设置\"中配置 SSH 连接信息后可使用远程终端。\x1b[0m\r\n\r\n"))

	shellPath := os.Getenv("SHELL")
	if shellPath == "" {
		shellPath = "/bin/bash"
	}
	cmd := exec.Command(shellPath, "--login")
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")

	tty, err := pty.Start(cmd)
	if err != nil {
		conn.WriteMessage(websocket.TextMessage,
			[]byte("failed to start shell: "+err.Error()+"\r\n"))
		return
	}
	defer func() {
		cmd.Process.Kill()
		tty.Close()
	}()

	var wg sync.WaitGroup
	wg.Add(2)

	// PTY → WS
	go func() {
		defer wg.Done()
		io.Copy(&wsWriter{conn}, tty)
	}()
	// WS → PTY
	go func() {
		defer wg.Done()
		for {
			_, data, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var sz termSize
			if json.Unmarshal(data, &sz) == nil && sz.Cols > 0 && sz.Rows > 0 {
				pty.Setsize(tty, &pty.Winsize{Rows: uint16(sz.Rows), Cols: uint16(sz.Cols)})
				continue
			}
			tty.Write(data)
		}
	}()

	wg.Wait()
}

// wsWriter is a simple io.Writer wrapping websocket.Conn
type wsWriter struct {
	conn *websocket.Conn
}

func (w *wsWriter) Write(p []byte) (int, error) {
	err := w.conn.WriteMessage(websocket.TextMessage, p)
	if err != nil {
		return 0, err
	}
	return len(p), nil
}

var _ io.Writer = &wsWriter{}
