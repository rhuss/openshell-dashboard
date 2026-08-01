package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTerminal_MissingTicket(t *testing.T) {
	app := &App{tickets: newTicketStore(context.Background())}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/workspaces/default/sandboxes/test/terminal", nil)
	w := httptest.NewRecorder()

	app.Terminal(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestTerminal_InvalidTicket(t *testing.T) {
	app := &App{tickets: newTicketStore(context.Background())}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/workspaces/default/sandboxes/test/terminal?ticket=invalid", nil)
	w := httptest.NewRecorder()

	app.Terminal(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestWsUpgrader_OriginValidation(t *testing.T) {
	app := &App{allowedOrigins: []string{"http://localhost:3000", "https://dashboard.example.com"}}
	upgrader := app.wsUpgrader()

	tests := []struct {
		name   string
		origin string
		want   bool
	}{
		{"empty origin allowed", "", true},
		{"matching origin allowed", "http://localhost:3000", true},
		{"second allowed origin", "https://dashboard.example.com", true},
		{"non-matching origin rejected", "https://evil.com", false},
		{"partial match rejected", "http://localhost:3001", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/terminal", nil)
			if tt.origin != "" {
				req.Header.Set("Origin", tt.origin)
			}
			got := upgrader.CheckOrigin(req)
			if got != tt.want {
				t.Errorf("CheckOrigin(%q) = %v, want %v", tt.origin, got, tt.want)
			}
		})
	}
}
