package handlers

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"sync"

	"github.com/creack/pty"
	"github.com/gorilla/websocket"
)

var termUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type termMessage struct {
	Type string `json:"type"`
	Data string `json:"data"`
}

type termSize struct {
	Cols uint16 `json:"cols"`
	Rows uint16 `json:"rows"`
}

type userInfo struct {
	Shell string
	Home  string
	UID   string
}

func getUserInfo(username string) userInfo {
	info := userInfo{Shell: "/bin/sh", Home: "/root", UID: "0"}
	f, err := os.Open("/etc/passwd")
	if err != nil {
		return info
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		parts := strings.Split(scanner.Text(), ":")
		if len(parts) >= 7 && parts[0] == username {
			if parts[6] != "" {
				info.Shell = parts[6]
			}
			if parts[5] != "" {
				info.Home = parts[5]
			}
			info.UID = parts[2]
			break
		}
	}
	return info
}

func (h *Handler) TerminalWS(w http.ResponseWriter, r *http.Request) {
	conn, err := termUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}
	defer conn.Close()

	user := GetUserFromContext(r)
	username := user.Username
	if username == "" {
		username = "root"
	}

	info := getUserInfo(username)

	cmd := exec.Command(info.Shell)
	cmd.Env = os.Environ()
	cmd.Env = append(cmd.Env, "TERM=xterm-256color")
	cmd.Env = append(cmd.Env, "HOME="+info.Home)
	cmd.Env = append(cmd.Env, "USER="+username)
	cmd.Env = append(cmd.Env, "LOGNAME="+username)
	cmd.Dir = info.Home

	ptmx, err := pty.Start(cmd)
	if err != nil {
		log.Printf("PTY start error: %v", err)
		conn.WriteJSON(termMessage{Type: "error", Data: err.Error()})
		return
	}
	defer func() {
		cmd.Process.Kill()
		cmd.Wait()
		ptmx.Close()
	}()

	var mu sync.Mutex

	mu.Lock()
	conn.WriteJSON(termMessage{Type: "shell", Data: info.Shell})
	mu.Unlock()

	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := ptmx.Read(buf)
			if err != nil {
				if err != io.EOF {
					log.Printf("PTY read error: %v", err)
				}
				conn.WriteJSON(termMessage{Type: "exit", Data: ""})
				return
			}
			mu.Lock()
			conn.WriteJSON(termMessage{Type: "output", Data: string(buf[:n])})
			mu.Unlock()
		}
	}()

	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			return
		}

		var msg termMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			continue
		}

		switch msg.Type {
		case "input":
			ptmx.Write([]byte(msg.Data))
		case "resize":
			var sz termSize
			if err := json.Unmarshal([]byte(msg.Data), &sz); err == nil {
				pty.Setsize(ptmx, &pty.Winsize{
					Rows: sz.Rows,
					Cols: sz.Cols,
				})
			}
		case "ping":
			mu.Lock()
			conn.WriteJSON(termMessage{Type: "pong", Data: ""})
			mu.Unlock()
		}
	}
}

func (h *Handler) TerminalExec(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Command string `json:"command"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request")
		return
	}

	user := GetUserFromContext(r)
	username := user.Username
	if username == "" {
		username = "root"
	}
	info := getUserInfo(username)

	cmd := exec.Command(info.Shell, "-c", req.Command)
	cmd.Dir = info.Home
	output, err := cmd.CombinedOutput()
	if err != nil {
		respondJSON(w, http.StatusOK, map[string]string{
			"output": string(output) + "\n" + err.Error(),
			"error":  err.Error(),
		})
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{
		"output": string(output),
	})
}

func (h *Handler) WebTerminal(w http.ResponseWriter, r *http.Request) {
	respondJSON(w, http.StatusOK, map[string]string{
		"message": "WebSocket terminal endpoint ready",
		"url":     "ws://" + r.Host + "/api/terminal/ws",
	})
}
