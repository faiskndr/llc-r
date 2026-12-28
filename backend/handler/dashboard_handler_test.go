package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"llc-r/backend/database"
	"llc-r/backend/model"
	"llc-r/backend/router"
)

func loginSeededStudent(t *testing.T, h http.Handler) string {
	t.Helper()

	body := `{"identifier":"siti.rahma@email.com","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("login failed with %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	return resp.Data.Token
}

func TestDashboardUpcomingClass(t *testing.T) {
	h := setupTestRouter(t)

	// Unauthenticated request -> 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/dashboard/upcoming-class", nil)
	unauthRec := httptest.NewRecorder()
	h.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", unauthRec.Code)
	}

	token := loginSeededStudent(t, h)

	req := httptest.NewRequest(http.MethodGet, "/api/dashboard/upcoming-class", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Data []struct {
			ID                 uint   `json:"id"`
			CourseID           uint   `json:"course_id"`
			IsStartToday       bool   `json:"is_start_today"`
			Category           string `json:"category"`
			Title              string `json:"title"`
			InstructorName     string `json:"instructor_name"`
			InstructorRole     string `json:"instructor_role"`
			InstructorInitials string `json:"instructor_initials"`
			LiveBadge          string `json:"live_badge"`
			MeetingInfo        string `json:"meeting_info"`
			DateLabel          string `json:"date_label"`
			TimeLabel          string `json:"time_label"`
			DetailHref         string `json:"detail_href"`
			JoinHref           string `json:"join_href"`
			Status             string `json:"status"`
			ScheduleLabel      string `json:"schedule_label"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode upcoming-class response: %v", err)
	}

	if len(resp.Data) != 2 {
		t.Fatalf("expected 2 upcoming classes from seed, got %d", len(resp.Data))
	}

	// First session: today's live class
	today := resp.Data[0]
	if !today.IsStartToday {
		t.Errorf("expected first session is_start_today=true, got false")
	}
	if today.InstructorInitials != "BS" {
		t.Errorf("expected initials BS, got %q", today.InstructorInitials)
	}
	if today.LiveBadge != "Hari Ini • 14:00 - 15:30 WIB" {
		t.Errorf("unexpected live_badge: %q", today.LiveBadge)
	}
	if today.TimeLabel != "14.00 - 15.30 WIB" {
		t.Errorf("unexpected time_label: %q", today.TimeLabel)
	}
	if today.MeetingInfo != "Zoom Meeting (Ruang Kelas 02 • Tautan Aktif)" {
		t.Errorf("unexpected meeting_info: %q", today.MeetingInfo)
	}
	if today.JoinHref != "https://zoom.us/j/edukasi-terbuka-02" {
		t.Errorf("unexpected join_href: %q", today.JoinHref)
	}

	// Second session: future upcoming class
	upcoming := resp.Data[1]
	if upcoming.IsStartToday {
		t.Errorf("expected second session is_start_today=false, got true")
	}
	if upcoming.InstructorInitials != "SD" {
		t.Errorf("expected initials SD, got %q", upcoming.InstructorInitials)
	}
	if upcoming.Status != "Tersedia" {
		t.Errorf("expected status Tersedia, got %q", upcoming.Status)
	}
	if upcoming.LiveBadge != "" {
		t.Errorf("expected empty live_badge for non-today session, got %q", upcoming.LiveBadge)
	}
	if !strings.HasSuffix(upcoming.ScheduleLabel, "• 10:00 - 11:30 WIB") {
		t.Errorf("unexpected schedule_label: %q", upcoming.ScheduleLabel)
	}

	// Invalid page -> 400
	badReq := httptest.NewRequest(http.MethodGet, "/api/dashboard/upcoming-class?page=0&limit=1", nil)
	badReq.Header.Set("Authorization", "Bearer "+token)
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid page, got %d", badRec.Code)
	}

	// Paginated request: page=2&limit=1 should return only the second session
	pageReq := httptest.NewRequest(http.MethodGet, "/api/dashboard/upcoming-class?page=2&limit=1", nil)
	pageReq.Header.Set("Authorization", "Bearer "+token)
	pageRec := httptest.NewRecorder()
	h.ServeHTTP(pageRec, pageReq)
	if pageRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on page 2, got %d: %s", pageRec.Code, pageRec.Body.String())
	}

	var pagedResp struct {
		Data []struct {
			ID           uint `json:"id"`
			IsStartToday bool `json:"is_start_today"`
		} `json:"data"`
		Pagination struct {
			Page       int   `json:"page"`
			Limit      int   `json:"limit"`
			Total      int64 `json:"total"`
			TotalPages int   `json:"total_pages"`
			HasPrev    bool  `json:"has_prev"`
			HasNext    bool  `json:"has_next"`
		} `json:"pagination"`
	}
	if err := json.NewDecoder(pageRec.Body).Decode(&pagedResp); err != nil {
		t.Fatalf("decode paged upcoming-class response: %v", err)
	}
	if len(pagedResp.Data) != 1 || pagedResp.Data[0].IsStartToday {
		t.Fatalf("expected 1 non-today session on page 2, got %+v", pagedResp.Data)
	}
	if pagedResp.Pagination.Page != 2 || pagedResp.Pagination.Limit != 1 || pagedResp.Pagination.Total != 2 || pagedResp.Pagination.TotalPages != 2 || !pagedResp.Pagination.HasPrev || pagedResp.Pagination.HasNext {
		t.Fatalf("unexpected upcoming-class pagination: %+v", pagedResp.Pagination)
	}
}

func TestDashboardActivityTodayOnly(t *testing.T) {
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

	// Add a non-today activity (yesterday and tomorrow) to ensure they are excluded
	var user model.User
	if err := db.Where("email = ?", "siti.rahma@email.com").First(&user).Error; err != nil {
		t.Fatalf("find seeded user: %v", err)
	}
	var course model.Course
	if err := db.First(&course).Error; err != nil {
		t.Fatalf("find seeded course: %v", err)
	}

	now := time.Now()
	yesterday := now.AddDate(0, 0, -1)
	tomorrow := now.AddDate(0, 0, 1)
	extraActivities := []model.Activity{
		{
			CourseID:    course.ID,
			UserID:      &user.ID,
			Variant:     "learning",
			Category:    course.Title,
			Title:       "Aktivitas Kemarin",
			ScheduledAt: &yesterday,
		},
		{
			CourseID:    course.ID,
			UserID:      &user.ID,
			Variant:     "evaluation",
			Category:    course.Title,
			Title:       "Aktivitas Besok",
			ScheduledAt: &tomorrow,
		},
	}
	if err := db.Create(&extraActivities).Error; err != nil {
		t.Fatalf("create extra activities: %v", err)
	}

	h := router.New(db)

	// Unauthenticated request -> 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/dashboard/activity", nil)
	unauthRec := httptest.NewRecorder()
	h.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", unauthRec.Code)
	}

	token := loginSeededStudent(t, h)

	req := httptest.NewRequest(http.MethodGet, "/api/dashboard/activity", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Data []struct {
			ID          uint   `json:"id"`
			CourseID    uint   `json:"course_id"`
			Variant     string `json:"variant"`
			Category    string `json:"category"`
			Title       string `json:"title"`
			Description string `json:"description"`
			Href        string `json:"href"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode activity response: %v", err)
	}

	if len(resp.Data) != 3 {
		t.Fatalf("expected 3 today activities, got %d: %+v", len(resp.Data), resp.Data)
	}

	for _, item := range resp.Data {
		if item.Title == "Aktivitas Kemarin" || item.Title == "Aktivitas Besok" {
			t.Errorf("non-today activity leaked into response: %+v", item)
		}
		if item.Variant == "" || item.Category == "" || item.Href == "" {
			t.Errorf("expected populated CardActivity fields, got %+v", item)
		}
	}
}

func TestDashboardSummary(t *testing.T) {
	h := setupTestRouter(t)

	// Unauthenticated request -> 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/dashboard/summary", nil)
	unauthRec := httptest.NewRecorder()
	h.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", unauthRec.Code)
	}

	// Primary student (has unit progress)
	token := loginSeededStudent(t, h)
	req := httptest.NewRequest(http.MethodGet, "/api/dashboard/summary", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Data struct {
			UserClassCount      int64   `json:"user_class_count"`
			CurrentSessionCount int64   `json:"current_session_count"`
			AverageProgress     float64 `json:"average_progress"`
			LearningStreak      int     `json:"learning_streak"`
		} `json:"data"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("decode summary response: %v", err)
	}

	if resp.Data.UserClassCount != 2 {
		t.Errorf("expected user_class_count=2, got %d", resp.Data.UserClassCount)
	}
	if resp.Data.LearningStreak != 7 {
		t.Errorf("expected learning_streak=7, got %d", resp.Data.LearningStreak)
	}
	if resp.Data.AverageProgress <= 0 {
		t.Errorf("expected positive average_progress for primary student, got %f", resp.Data.AverageProgress)
	}

	// Second student (no unit progress rows -> should return 0 instead of 500)
	budiLoginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"identifier":"budi.santoso@email.com","password":"password123"}`))
	budiLoginReq.Header.Set("Content-Type", "application/json")
	budiLoginRec := httptest.NewRecorder()
	h.ServeHTTP(budiLoginRec, budiLoginReq)
	if budiLoginRec.Code != http.StatusOK {
		t.Fatalf("budi login failed: %d", budiLoginRec.Code)
	}
	var budiLogin struct {
		Data struct {
			Token string `json:"token"`
		} `json:"data"`
	}
	if err := json.NewDecoder(budiLoginRec.Body).Decode(&budiLogin); err != nil {
		t.Fatalf("decode budi login: %v", err)
	}

	budiReq := httptest.NewRequest(http.MethodGet, "/api/dashboard/summary", nil)
	budiReq.Header.Set("Authorization", "Bearer "+budiLogin.Data.Token)
	budiRec := httptest.NewRecorder()
	h.ServeHTTP(budiRec, budiReq)
	if budiRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for user with no progress rows, got %d: %s", budiRec.Code, budiRec.Body.String())
	}
}

func TestDashboardMyClassPagination(t *testing.T) {
	h := setupTestRouter(t)

	// Unauthenticated -> 401
	unauthReq := httptest.NewRequest(http.MethodGet, "/api/dashboard/my-class", nil)
	unauthRec := httptest.NewRecorder()
	h.ServeHTTP(unauthRec, unauthReq)
	if unauthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", unauthRec.Code)
	}

	token := loginSeededStudent(t, h)

	// Invalid page -> 400
	badReq := httptest.NewRequest(http.MethodGet, "/api/dashboard/my-class?page=0&limit=1", nil)
	badReq.Header.Set("Authorization", "Bearer "+token)
	badRec := httptest.NewRecorder()
	h.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid page, got %d", badRec.Code)
	}

	type myClassPayload struct {
		Data []struct {
			ClassID                 uint   `json:"class_id"`
			ClassCode               string `json:"class_code"`
			Title                   string `json:"title"`
			MaterialsCount          int16  `json:"materials_count"`
			CompletedMaterialsCount int16  `json:"completed_materials_count"`
			QuizzesCount            int16  `json:"quizzes_count"`
			SessionBadge            string `json:"session_badge"`
		} `json:"data"`
		Pagination struct {
			Page       int   `json:"page"`
			Limit      int   `json:"limit"`
			Total      int64 `json:"total"`
			TotalPages int   `json:"total_pages"`
			HasPrev    bool  `json:"has_prev"`
			HasNext    bool  `json:"has_next"`
		} `json:"pagination"`
	}

	// Page 1, limit 1
	req1 := httptest.NewRequest(http.MethodGet, "/api/dashboard/my-class?page=1&limit=1", nil)
	req1.Header.Set("Authorization", "Bearer "+token)
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on page 1, got %d: %s", rec1.Code, rec1.Body.String())
	}

	var p1 myClassPayload
	if err := json.NewDecoder(rec1.Body).Decode(&p1); err != nil {
		t.Fatalf("decode page 1: %v", err)
	}
	if len(p1.Data) != 1 {
		t.Fatalf("expected 1 class on page 1, got %d", len(p1.Data))
	}
	if p1.Pagination.Page != 1 || p1.Pagination.Limit != 1 || p1.Pagination.Total != 2 || p1.Pagination.TotalPages != 2 || p1.Pagination.HasPrev || !p1.Pagination.HasNext {
		t.Fatalf("unexpected page 1 pagination: %+v", p1.Pagination)
	}
	if p1.Data[0].SessionBadge == "" {
		t.Errorf("expected non-empty session_badge")
	}

	// Page 2, limit 1
	req2 := httptest.NewRequest(http.MethodGet, "/api/dashboard/my-class?page=2&limit=1", nil)
	req2.Header.Set("Authorization", "Bearer "+token)
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on page 2, got %d: %s", rec2.Code, rec2.Body.String())
	}

	var p2 myClassPayload
	if err := json.NewDecoder(rec2.Body).Decode(&p2); err != nil {
		t.Fatalf("decode page 2: %v", err)
	}
	if len(p2.Data) != 1 {
		t.Fatalf("expected 1 class on page 2, got %d", len(p2.Data))
	}
	if p2.Pagination.Page != 2 || !p2.Pagination.HasPrev || p2.Pagination.HasNext {
		t.Fatalf("unexpected page 2 pagination: %+v", p2.Pagination)
	}
	if p1.Data[0].ClassID == p2.Data[0].ClassID {
		t.Errorf("expected different classes across pages, both returned class_id=%d", p1.Data[0].ClassID)
	}
}
