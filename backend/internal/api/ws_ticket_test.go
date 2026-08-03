package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Gkrumbach07/openshell-dashboard/backend/internal/auth"
)

func TestTicketStore_IssueAndValidate(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := newTicketStore(ctx)

	ticket, err := store.issue("jwt-token", &auth.Claims{Email: "user@test.com"})
	if err != nil {
		t.Fatalf("issue failed: %v", err)
	}
	if len(ticket) != 64 {
		t.Errorf("ticket length = %d, want 64 hex chars", len(ticket))
	}

	jwt, claims, ok := store.validate(ticket)
	if !ok {
		t.Fatal("validate returned false for valid ticket")
	}
	if jwt != "jwt-token" {
		t.Errorf("jwt = %q, want %q", jwt, "jwt-token")
	}
	if claims.Email != "user@test.com" {
		t.Errorf("email = %q, want %q", claims.Email, "user@test.com")
	}
}

func TestTicketStore_SingleUse(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := newTicketStore(ctx)

	ticket, _ := store.issue("jwt", &auth.Claims{})
	store.validate(ticket)

	_, _, ok := store.validate(ticket)
	if ok {
		t.Error("second validate should return false (single-use)")
	}
}

func TestTicketStore_Expiry(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := newTicketStore(ctx)

	ticket, _ := store.issue("jwt", &auth.Claims{})

	store.mu.Lock()
	if entry, ok := store.tickets[ticket]; ok {
		entry.expiry = time.Now().Add(-time.Second)
		store.tickets[ticket] = entry
	}
	store.mu.Unlock()

	_, _, ok := store.validate(ticket)
	if ok {
		t.Error("validate should return false for expired ticket")
	}
}

func TestTicketStore_InvalidTicket(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := newTicketStore(ctx)

	_, _, ok := store.validate("nonexistent")
	if ok {
		t.Error("validate should return false for nonexistent ticket")
	}
}

func TestTicketStore_MaxTickets(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	store := newTicketStore(ctx)

	for i := 0; i < maxTickets; i++ {
		if _, err := store.issue("jwt", &auth.Claims{}); err != nil {
			t.Fatalf("issue %d failed: %v", i, err)
		}
	}

	_, err := store.issue("jwt", &auth.Claims{})
	if err == nil {
		t.Error("issue should fail when store is full")
	}
}

func TestIssueTicket_NoAuth(t *testing.T) {
	app := &App{tickets: newTicketStore(context.Background())}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/ws-ticket", nil)
	w := httptest.NewRecorder()

	app.IssueTicket(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d, want %d", w.Code, http.StatusUnauthorized)
	}
}

func TestIssueTicket_WithAuth(t *testing.T) {
	app := &App{tickets: newTicketStore(context.Background())}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/ws-ticket", nil)
	ctx := auth.WithToken(req.Context(), "test-jwt")
	ctx = auth.WithClaims(ctx, &auth.Claims{Email: "user@test.com"})
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	app.IssueTicket(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", w.Code, http.StatusOK)
	}
}
