package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"llc-r/api/internal/database"
	"llc-r/api/internal/router"
)

func setupTestRouter(t *testing.T) http.Handler {
	t.Helper()

	db, err := database.Connect(":memory:")
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate test db: %v", err)
	}
	if err := database.Seed(db); err != nil {
		t.Fatalf("seed test db: %v", err)
	}

	return router.New(db)
}

func TestAuthLoginMeLogoutFlow(t *testing.T) {
	h := setupTestRouter(t)

	// 1. Login with seeded student email
	body := `{"identifier":"siti.rahma@email.com","password":"password123","remember":true}`
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	var loginResp struct {
		Data struct {
			Token     string `json:"token"`
			TokenType string `json:"token_type"`
			User      struct {
				Email string `json:"email"`
				Role  string `json:"role"`
			} `json:"user"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&loginResp); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if loginResp.Data.Token == "" {
		t.Fatal("expected non-empty token")
	}
	if loginResp.Data.User.Email != "siti.rahma@email.com" || loginResp.Data.User.Role != "student" {
		t.Fatalf("unexpected user payload: %+v", loginResp.Data.User)
	}

	// 2. GET /api/auth/me with Bearer token
	meReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+loginResp.Data.Token)
	meRec := httptest.NewRecorder()
	h.ServeHTTP(meRec, meReq)

	if meRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/auth/me, got %d: %s", meRec.Code, meRec.Body.String())
	}

	// 3. POST /api/auth/logout
	logoutReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logoutReq.Header.Set("Authorization", "Bearer "+loginResp.Data.Token)
	logoutRec := httptest.NewRecorder()
	h.ServeHTTP(logoutRec, logoutReq)

	if logoutRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/auth/logout, got %d: %s", logoutRec.Code, logoutRec.Body.String())
	}

	// 4. GET /api/auth/me after logout must return 401
	meAfterReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meAfterReq.Header.Set("Authorization", "Bearer "+loginResp.Data.Token)
	meAfterRec := httptest.NewRecorder()
	h.ServeHTTP(meAfterRec, meAfterReq)

	if meAfterRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", meAfterRec.Code)
	}
}

func TestAuthLoginWithStudentCodeAndErrors(t *testing.T) {
	h := setupTestRouter(t)

	// Login with student_code
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"identifier":"ET-2025-001","password":"password123"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 with student_code, got %d: %s", rec.Code, rec.Body.String())
	}

	// Wrong password -> 401
	badReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"identifier":"siti.rahma@email.com","password":"wrong"}`))
	badReq.Header.Set("Content-Type", "application/json")
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)

	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for wrong password, got %d", badRec.Code)
	}

	// Empty payload -> 400
	emptyReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"identifier":"","password":""}`))
	emptyReq.Header.Set("Content-Type", "application/json")
	emptyRec := httptest.NewRecorder()
	h.ServeHTTP(emptyRec, emptyReq)

	if emptyRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty credentials, got %d", emptyRec.Code)
	}
}
