package api

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"

	"github.com/Gkrumbach07/openshell-dashboard/backend/internal/auth"
)

type resizeMessage struct {
	Type string `json:"type"`
	Cols uint32 `json:"cols"`
	Rows uint32 `json:"rows"`
}

func (app *App) wsUpgrader() websocket.Upgrader {
	return websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			origin := r.Header.Get("Origin")
			if origin == "" {
				return true
			}
			for _, allowed := range app.allowedOrigins {
				if origin == allowed {
					return true
				}
			}
			return false
		},
	}
}

const (
	maxCols     uint32 = 500
	maxRows     uint32 = 200
	wsReadLimit int64  = 64 * 1024
)

func (app *App) Terminal(w http.ResponseWriter, r *http.Request) {
	workspace := chi.URLParam(r, "workspace")
	name := chi.URLParam(r, "name")

	ticketStr := r.URL.Query().Get("ticket")
	if ticketStr == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing ticket")
		return
	}
	jwt, claims, ok := app.tickets.validate(ticketStr)
	if !ok {
		writeError(w, http.StatusUnauthorized, "unauthorized", "invalid, expired, or already-used ticket")
		return
	}

	ctx := auth.WithToken(r.Context(), jwt)
	ctx = auth.WithClaims(ctx, claims)

	cols := uint32(80)
	rows := uint32(24)
	if c, err := strconv.ParseUint(r.URL.Query().Get("cols"), 10, 32); err == nil {
		cols = uint32(c)
	}
	if ro, err := strconv.ParseUint(r.URL.Query().Get("rows"), 10, 32); err == nil {
		rows = uint32(ro)
	}
	if cols > maxCols {
		cols = maxCols
	}
	if rows > maxRows {
		rows = maxRows
	}
	command := r.URL.Query().Get("command")
	if command == "" {
		command = "/bin/bash"
	}

	upgrader := app.wsUpgrader()
	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		slog.Error("websocket upgrade failed", "error", err)
		return
	}
	defer ws.Close()
	ws.SetReadLimit(wsReadLimit)

	var wsMu sync.Mutex
	wsWrite := func(msgType int, data []byte) error {
		wsMu.Lock()
		defer wsMu.Unlock()
		return ws.WriteMessage(msgType, data)
	}
	wsClose := func(code int, reason string) {
		wsMu.Lock()
		defer wsMu.Unlock()
		ws.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(code, reason))
	}

	userEmail := ""
	if claims != nil {
		userEmail = claims.Email
	}
	startTime := time.Now()
	slog.Info("terminal session opened",
		"user", userEmail,
		"workspace", workspace,
		"sandbox", name,
		"cols", cols,
		"rows", rows,
		"command", command,
	)

	var closeOnce sync.Once
	logClose := func(reason string) {
		closeOnce.Do(func() {
			logSessionClose(userEmail, workspace, name, startTime, reason)
		})
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	session, err := app.client.Exec().Interactive(ctx, workspace, name, []string{command}, cols, rows)
	if err != nil {
		slog.Error("interactive session failed", "error", err)
		wsClose(websocket.CloseInternalServerErr, "failed to start shell")
		logClose("error")
		return
	}
	defer session.Close()

	idleReset := make(chan struct{}, 1)
	idleTimeout := app.terminalIdleTimeout
	if idleTimeout == 0 {
		idleTimeout = 30 * time.Minute
	}

	// session.Read -> WS
	go func() {
		defer cancel()
		buf := make([]byte, 4096)
		for {
			n, err := session.Read(buf)
			if n > 0 {
				if writeErr := wsWrite(websocket.BinaryMessage, buf[:n]); writeErr != nil {
					logClose("client_disconnect")
					return
				}
				select {
				case idleReset <- struct{}{}:
				default:
				}
			}
			if err != nil {
				if err == io.EOF {
					exitCode, _ := session.ExitCode()
					wsClose(websocket.CloseNormalClosure, "exit:"+strconv.Itoa(exitCode))
					logClose("exit")
				} else {
					wsClose(websocket.CloseGoingAway, "sandbox disconnected")
					logClose("disconnect")
				}
				return
			}
		}
	}()

	// Idle timeout monitor
	go func() {
		timer := time.NewTimer(idleTimeout)
		defer timer.Stop()
		for {
			select {
			case <-timer.C:
				wsClose(websocket.CloseNormalClosure, "idle timeout")
				logClose("idle_timeout")
				cancel()
				return
			case <-idleReset:
				if !timer.Stop() {
					select {
					case <-timer.C:
					default:
					}
				}
				timer.Reset(idleTimeout)
			case <-ctx.Done():
				return
			}
		}
	}()

	// WS -> session.Write/Resize
	for {
		msgType, data, err := ws.ReadMessage()
		if err != nil {
			cancel()
			logClose("client_disconnect")
			return
		}
		select {
		case idleReset <- struct{}{}:
		default:
		}
		if msgType == websocket.TextMessage {
			var resize resizeMessage
			if json.Unmarshal(data, &resize) == nil && resize.Type == "resize" {
				session.Resize(resize.Cols, resize.Rows)
				continue
			}
		}
		if _, err := session.Write(data); err != nil {
			cancel()
			logClose("write_error")
			return
		}
	}
}

func logSessionClose(user, workspace, sandbox string, start time.Time, reason string) {
	slog.Info("terminal session closed",
		"user", user,
		"workspace", workspace,
		"sandbox", sandbox,
		"duration", time.Since(start).Round(time.Millisecond).String(),
		"reason", reason,
	)
}
