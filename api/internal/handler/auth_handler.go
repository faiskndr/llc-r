package handler

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"gorm.io/gorm"

	"llc-r/api/internal/model"
)

const (
	sessionDurationDefault  = 24 * time.Hour
	sessionDurationRemember = 30 * 24 * time.Hour
)

type AuthHandler struct {
	db *gorm.DB
}

func NewAuthHandler(db *gorm.DB) *AuthHandler {
	return &AuthHandler{db: db}
}

type loginRequest struct {
	Identifier string `json:"identifier"`
	Email      string `json:"email"`
	Password   string `json:"password"`
	Remember   bool   `json:"remember"`
}

type authUserResponse struct {
	ID                 uint       `json:"id"`
	StudentCode        *string    `json:"student_code,omitempty"`
	FullName           string     `json:"full_name"`
	Email              string     `json:"email"`
	AuthProvider       string     `json:"auth_provider"`
	Role               string     `json:"role"`
	AvatarURL          *string    `json:"avatar_url,omitempty"`
	Status             string     `json:"status"`
	SemesterLabel      string     `json:"semester_label"`
	LevelLabel         string     `json:"level_label"`
	AcademicPeriod     string     `json:"academic_period"`
	LearningStreakDays int        `json:"learning_streak_days"`
	LastLoginAt        *time.Time `json:"last_login_at,omitempty"`
}

type loginResponse struct {
	Token     string           `json:"token"`
	TokenType string           `json:"token_type"`
	ExpiresAt time.Time        `json:"expires_at"`
	User      authUserResponse `json:"user"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	identifier := strings.TrimSpace(req.Identifier)
	if identifier == "" {
		identifier = strings.TrimSpace(req.Email)
	}

	if identifier == "" || req.Password == "" {
		WriteError(w, http.StatusBadRequest, "identifier and password are required")
		return
	}

	var user model.User
	err := h.db.
		Where("LOWER(email) = LOWER(?) OR LOWER(student_code) = LOWER(?)", identifier, identifier).
		First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			WriteError(w, http.StatusUnauthorized, "email/ID peserta atau kata sandi salah")
			return
		}
		WriteError(w, http.StatusInternalServerError, "failed to authenticate user")
		return
	}

	if user.Status != "active" {
		WriteError(w, http.StatusForbidden, "akun tidak aktif")
		return
	}

	if user.PasswordHash == nil || !verifyPassword(req.Password, *user.PasswordHash) {
		WriteError(w, http.StatusUnauthorized, "email/ID peserta atau kata sandi salah")
		return
	}

	rawToken, err := generateSessionToken()
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to create session token")
		return
	}

	now := time.Now()
	expiresAt := now.Add(sessionDurationDefault)
	if req.Remember {
		expiresAt = now.Add(sessionDurationRemember)
	}

	userAgent := strings.TrimSpace(r.UserAgent())
	var userAgentPtr *string
	if userAgent != "" {
		userAgentPtr = &userAgent
	}

	ipAddr := extractClientIP(r)
	var ipAddrPtr *string
	if ipAddr != "" {
		ipAddrPtr = &ipAddr
	}

	session := model.UserSession{
		UserID:           user.ID,
		RefreshTokenHash: hashToken(rawToken),
		RememberMe:       req.Remember,
		UserAgent:        userAgentPtr,
		IPAddress:        ipAddrPtr,
		ExpiresAt:        expiresAt,
	}

	if err := h.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&session).Error; err != nil {
			return err
		}
		return tx.Model(&user).Update("last_login_at", now).Error
	}); err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to persist session")
		return
	}

	user.LastLoginAt = &now

	WriteJSON(w, http.StatusOK, map[string]any{
		"data": loginResponse{
			Token:     rawToken,
			TokenType: "Bearer",
			ExpiresAt: expiresAt,
			User:      toAuthUserResponse(user),
		},
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	token, ok := extractBearerToken(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "missing or invalid authorization header")
		return
	}

	var session model.UserSession
	err := h.db.
		Preload("User").
		Where("refresh_token_hash = ? AND revoked_at IS NULL AND expires_at > ?", hashToken(token), time.Now()).
		First(&session).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			WriteError(w, http.StatusUnauthorized, "invalid or expired session")
			return
		}
		WriteError(w, http.StatusInternalServerError, "failed to verify session")
		return
	}

	if session.User == nil || session.User.Status != "active" {
		WriteError(w, http.StatusUnauthorized, "user not active")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"data": toAuthUserResponse(*session.User),
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	token, ok := extractBearerToken(r)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "missing or invalid authorization header")
		return
	}

	now := time.Now()
	result := h.db.
		Model(&model.UserSession{}).
		Where("refresh_token_hash = ? AND revoked_at IS NULL", hashToken(token)).
		Update("revoked_at", now)
	if result.Error != nil {
		WriteError(w, http.StatusInternalServerError, "failed to revoke session")
		return
	}
	if result.RowsAffected == 0 {
		WriteError(w, http.StatusUnauthorized, "invalid or already revoked session")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"message": "logout successful",
	})
}

func toAuthUserResponse(u model.User) authUserResponse {
	return authUserResponse{
		ID:                 u.ID,
		StudentCode:        u.StudentCode,
		FullName:           u.FullName,
		Email:              u.Email,
		AuthProvider:       u.AuthProvider,
		Role:               u.Role,
		AvatarURL:          u.AvatarURL,
		Status:             u.Status,
		SemesterLabel:      u.SemesterLabel,
		LevelLabel:         u.LevelLabel,
		AcademicPeriod:     u.AcademicPeriod,
		LearningStreakDays: u.LearningStreakDays,
		LastLoginAt:        u.LastLoginAt,
	}
}

func verifyPassword(rawPassword, storedHash string) bool {
	sum := sha256.Sum256([]byte(rawPassword))
	computed := "sha256:" + hex.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(computed), []byte(storedHash)) == 1
}

func generateSessionToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func hashToken(rawToken string) string {
	sum := sha256.Sum256([]byte(rawToken))
	return hex.EncodeToString(sum[:])
}

func extractBearerToken(r *http.Request) (string, bool) {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if authHeader == "" {
		return "", false
	}
	parts := strings.SplitN(authHeader, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", false
	}
	return token, true
}

func extractClientIP(r *http.Request) string {
	if forwarded := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); forwarded != "" {
		parts := strings.Split(forwarded, ",")
		return strings.TrimSpace(parts[0])
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil {
		return host
	}
	return strings.TrimSpace(r.RemoteAddr)
}
