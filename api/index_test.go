package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandlerRewrittenHealthAndLogin(t *testing.T) {
	t.Setenv("DB_DSN", ":memory:")

	// 1. Health check via Vercel rewrite query (?__path=health)
	req := httptest.NewRequest(http.MethodGet, "/api/index?__path=health", nil)
	rec := httptest.NewRecorder()
	Handler(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for health, got %d: %s", rec.Code, rec.Body.String())
	}

	// 2. Login via Vercel rewrite query (?__path=auth/login) using seeded student
	body := `{"identifier":"siti.rahma@email.com","password":"password123"}`
	loginReq := httptest.NewRequest(http.MethodPost, "/api/index?__path=auth/login", strings.NewReader(body))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	Handler(loginRec, loginReq)

	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for login, got %d: %s", loginRec.Code, loginRec.Body.String())
	}

	var resp struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.Unmarshal(loginRec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode login response: %v", err)
	}
	if resp.Data.Token == "" {
		t.Fatalf("expected non-empty session token")
	}
}
