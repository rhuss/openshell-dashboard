package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/Gkrumbach07/openshell-dashboard/backend/internal/auth"
)

const maxTickets = 10000

type wsTicket struct {
	jwt    string
	claims *auth.Claims
	expiry time.Time
}

type ticketStore struct {
	mu      sync.Mutex
	tickets map[string]wsTicket
}

func newTicketStore(ctx context.Context) *ticketStore {
	s := &ticketStore{tickets: make(map[string]wsTicket)}
	go s.cleanupLoop(ctx)
	return s
}

func (s *ticketStore) issue(jwt string, claims *auth.Claims) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	ticket := hex.EncodeToString(b)
	s.mu.Lock()
	if len(s.tickets) >= maxTickets {
		s.mu.Unlock()
		return "", fmt.Errorf("ticket store full")
	}
	s.tickets[ticket] = wsTicket{
		jwt:    jwt,
		claims: claims,
		expiry: time.Now().Add(30 * time.Second),
	}
	s.mu.Unlock()
	return ticket, nil
}

func (s *ticketStore) validate(ticket string) (string, *auth.Claims, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.tickets[ticket]
	if !ok {
		return "", nil, false
	}
	delete(s.tickets, ticket)
	if time.Now().After(t.expiry) {
		return "", nil, false
	}
	return t.jwt, t.claims, true
}

func (s *ticketStore) cleanupLoop(ctx context.Context) {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.mu.Lock()
			now := time.Now()
			for k, v := range s.tickets {
				if now.After(v.expiry) {
					delete(s.tickets, k)
				}
			}
			s.mu.Unlock()
		case <-ctx.Done():
			return
		}
	}
}

func (app *App) IssueTicket(w http.ResponseWriter, r *http.Request) {
	jwt := auth.TokenFromContext(r.Context())
	claims := auth.ClaimsFromContext(r.Context())
	if jwt == "" {
		writeError(w, http.StatusUnauthorized, "unauthorized", "missing bearer token")
		return
	}
	ticket, err := app.tickets.issue(jwt, claims)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "ticket_error", "failed to generate ticket")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"ticket": ticket})
}
