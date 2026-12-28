package handler

import (
	"fmt"
	"llc-r/backend/model"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"
)

type DashboardHandler struct {
	db *gorm.DB
}

func NewDashboardHandler(db *gorm.DB) *DashboardHandler {
	return &DashboardHandler{db: db}
}

type MyClassResponse struct {
	ClassId                 uint   `json:"class_id"`
	ClassCode               string `json:"class_code"`
	Status                  string `json:"status"`
	MeetingStatus           string `json:"meeting_status"`
	Title                   string `json:"title"`
	Instructor              string `json:"instructor"`
	MaterialsCount          int16  `json:"materials_count"`
	CompletedMaterialsCount int16  `json:"completed_materials_count"`
	QuizzesCount            int16  `json:"quizzes_count"`
	SessionBadge            string `json:"session_badge"`
}

type PaginationMeta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
	HasPrev    bool  `json:"has_prev"`
	HasNext    bool  `json:"has_next"`
}

type UpcomingClassResponse struct {
	ID                 uint   `json:"id"`
	CourseID           uint   `json:"course_id"`
	IsStartToday       bool   `json:"is_start_today"`
	Category           string `json:"category"`
	Title              string `json:"title"`
	InstructorName     string `json:"instructor_name"`
	InstructorRole     string `json:"instructor_role"`
	InstructorInitials string `json:"instructor_initials"`
	// Props khusus kartu Live Class (isStartToday = true)
	LiveBadge   string `json:"live_badge"`
	MeetingInfo string `json:"meeting_info"`
	DateLabel   string `json:"date_label"`
	TimeLabel   string `json:"time_label"`
	DetailHref  string `json:"detail_href"`
	JoinHref    string `json:"join_href"`
	// Props khusus kartu Upcoming Class (isStartToday = false)
	Status        string `json:"status"`
	ScheduleLabel string `json:"schedule_label"`
}

type ActivityResponse struct {
	ID          uint   `json:"id"`
	CourseID    uint   `json:"course_id"`
	Variant     string `json:"variant"`
	Category    string `json:"category"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Href        string `json:"href"`
}

func (h *DashboardHandler) Summary(w http.ResponseWriter, r *http.Request) {
	session, ok := r.Context().Value("session").(*model.UserSession)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "invalid or expired session")
		return
	}

	userClassCount := int64(0)
	if err := h.db.Model(&model.CourseEnrollment{}).Where("user_id = ?", session.UserID).Count(&userClassCount).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to fetch user class")
		return
	}

	currentSessionCount := int64(0)
	if err := h.db.Model(&model.CourseEnrollment{}).
		Joins("JOIN courses ON courses.id = course_enrollments.course_id").
		Joins("JOIN class_sessions ON class_sessions.course_id = courses.id").
		Where("course_enrollments.user_id = ?", session.UserID).
		Where("class_sessions.start_time > ?", time.Now()).
		Count(&currentSessionCount).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to fetch current session")
		return
	}

	avgProgress := float64(0)
	if err := h.db.Model(&model.UserUnitProgress{}).
		Where("user_id = ?", session.UserID).
		Select("COALESCE(AVG(progress_percent), 0)").Scan(&avgProgress).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to fetch average progress")
		return
	}

	learningStreak := session.User.LearningStreakDays

	WriteJSON(w, http.StatusOK, map[string]any{"data": map[string]any{
		"user_class_count":      userClassCount,
		"current_session_count": currentSessionCount,
		"average_progress":      avgProgress,
		"learning_streak":       learningStreak,
	}})
}

func parsePaginationParams(r *http.Request, defaultLimit, maxLimit int) (int, int, string) {
	page := 1
	if rawPage := strings.TrimSpace(r.URL.Query().Get("page")); rawPage != "" {
		parsed, err := strconv.Atoi(rawPage)
		if err != nil || parsed < 1 {
			return 0, 0, "invalid page parameter"
		}
		page = parsed
	}

	limit := defaultLimit
	if rawLimit := strings.TrimSpace(r.URL.Query().Get("limit")); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed < 1 {
			return 0, 0, "invalid limit parameter"
		}
		if parsed > maxLimit {
			parsed = maxLimit
		}
		limit = parsed
	}

	return page, limit, ""
}

func buildPaginationMeta(page, limit int, total int64) PaginationMeta {
	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(limit) - 1) / int64(limit))
	}
	return PaginationMeta{
		Page:       page,
		Limit:      limit,
		Total:      total,
		TotalPages: totalPages,
		HasPrev:    page > 1 && totalPages > 0,
		HasNext:    page < totalPages,
	}
}

func (h *DashboardHandler) MyClass(w http.ResponseWriter, r *http.Request) {
	session, ok := r.Context().Value("session").(*model.UserSession)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "invalid or expired session")
		return
	}

	page, limit, errMsg := parsePaginationParams(r, 10, 50)
	if errMsg != "" {
		WriteError(w, http.StatusBadRequest, errMsg)
		return
	}

	baseQuery := h.db.Model(&model.CourseEnrollment{}).
		Joins("JOIN courses ON courses.id = course_enrollments.course_id AND courses.deleted_at IS NULL").
		Where("course_enrollments.user_id = ?", session.UserID)

	var total int64
	if err := baseQuery.Count(&total).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to count user classes")
		return
	}

	offset := (page - 1) * limit
	classes := []model.CourseEnrollment{}
	if err := baseQuery.
		Preload("Course.Modules.Units.UserProgress", "user_id = ?", session.UserID).
		Preload("Course.Quizzes").
		Preload("Course.Sessions").
		Order("course_enrollments.enrolled_at DESC, course_enrollments.id ASC").
		Limit(limit).
		Offset(offset).
		Find(&classes).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to fetch user class")
		return
	}

	userCompletedMaterialsMap := make(map[uint]int16)
	materialsCountMap := make(map[uint]int16)
	quizCountMap := make(map[uint]int16)

	for _, c := range classes {
		if c.Course == nil {
			continue
		}
		for _, module := range c.Course.Modules {
			for _, unit := range module.Units {
				for _, p := range unit.UserProgress {
					if p.Status == "completed" {
						userCompletedMaterialsMap[c.ID]++
					}
				}
				materialsCountMap[c.ID]++
			}
		}

		quizCountMap[c.ID] = int16(len(c.Course.Quizzes))
	}

	now := time.Now()
	response := make([]MyClassResponse, 0, len(classes))
	for _, c := range classes {
		if c.Course == nil {
			continue
		}

		meetingStatus := c.Course.MeetingStatus
		if meetingStatus == "" {
			meetingStatus = "Mendatang"
		}
		for _, s := range c.Course.Sessions {
			if !now.Before(s.StartTime) && !now.After(s.EndTime) {
				meetingStatus = "Sedang Berlangsung"
				break
			}
		}

		classCode := ""
		if c.Course.CourseCode != nil {
			classCode = *c.Course.CourseCode
		}

		response = append(response, MyClassResponse{
			ClassId:                 c.CourseID,
			ClassCode:               classCode,
			Status:                  c.Course.Status,
			MeetingStatus:           meetingStatus,
			Title:                   c.Course.Title,
			Instructor:              c.Course.InstructorName,
			MaterialsCount:          materialsCountMap[c.ID],
			CompletedMaterialsCount: userCompletedMaterialsMap[c.ID],
			QuizzesCount:            quizCountMap[c.ID],
			SessionBadge:            c.Course.SessionBadge,
		})
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"data":       response,
		"pagination": buildPaginationMeta(page, limit, total),
	})
}

func (h *DashboardHandler) UpcomingClass(w http.ResponseWriter, r *http.Request) {
	session, ok := r.Context().Value("session").(*model.UserSession)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "invalid or expired session")
		return
	}

	page, limit, errMsg := parsePaginationParams(r, 10, 50)
	if errMsg != "" {
		WriteError(w, http.StatusBadRequest, errMsg)
		return
	}

	now := time.Now()
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	baseQuery := h.db.Model(&model.ClassSession{}).
		Joins("JOIN course_enrollments ON course_enrollments.course_id = class_sessions.course_id").
		Where("course_enrollments.user_id = ?", session.UserID).
		Where("class_sessions.end_time >= ?", startOfToday)

	var total int64
	if err := baseQuery.Count(&total).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to count upcoming classes")
		return
	}

	offset := (page - 1) * limit
	var sessions []model.ClassSession
	if err := baseQuery.
		Order("class_sessions.start_time ASC, class_sessions.id ASC").
		Limit(limit).
		Offset(offset).
		Find(&sessions).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to fetch upcoming classes")
		return
	}

	response := make([]UpcomingClassResponse, 0, len(sessions))
	for _, s := range sessions {
		startLocal := s.StartTime.In(now.Location())
		endLocal := s.EndTime.In(now.Location())

		sy, sm, sd := startLocal.Date()
		ny, nm, nd := now.Date()
		isStartToday := sy == ny && sm == nm && sd == nd

		dateLabel := formatIndonesianDate(startLocal)
		colonTimeRange := fmt.Sprintf("%s - %s WIB", startLocal.Format("15:04"), endLocal.Format("15:04"))
		dotTimeRange := fmt.Sprintf("%s - %s WIB", startLocal.Format("15.04"), endLocal.Format("15.04"))

		instructorRole := s.InstructorRole
		if instructorRole == "" {
			instructorRole = "Instruktur Pengajar"
		}

		meetingInfo := ""
		if s.MeetingInfo != nil {
			meetingInfo = *s.MeetingInfo
		}

		joinHref := ""
		if s.MeetingURL != nil {
			joinHref = *s.MeetingURL
		}

		item := UpcomingClassResponse{
			ID:                 s.ID,
			CourseID:           s.CourseID,
			IsStartToday:       isStartToday,
			Category:           s.Category,
			Title:              s.Title,
			InstructorName:     s.InstructorName,
			InstructorRole:     instructorRole,
			InstructorInitials: getInstructorInitials(s.InstructorName),
			MeetingInfo:        meetingInfo,
			DateLabel:          dateLabel,
			TimeLabel:          dotTimeRange,
			DetailHref:         fmt.Sprintf("/sessions/%d", s.ID),
			JoinHref:           joinHref,
			Status:             formatSessionStatus(s.Status),
			ScheduleLabel:      fmt.Sprintf("%s • %s", dateLabel, colonTimeRange),
		}

		if isStartToday {
			item.LiveBadge = fmt.Sprintf("Hari Ini • %s", colonTimeRange)
		}

		response = append(response, item)
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"data":       response,
		"pagination": buildPaginationMeta(page, limit, total),
	})
}

func (h *DashboardHandler) Activity(w http.ResponseWriter, r *http.Request) {
	session, ok := r.Context().Value("session").(*model.UserSession)
	if !ok {
		WriteError(w, http.StatusUnauthorized, "invalid or expired session")
		return
	}

	now := time.Now()
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	startOfTomorrow := startOfToday.AddDate(0, 0, 1)

	var activities []model.Activity
	if err := h.db.Model(&model.Activity{}).
		Joins("JOIN course_enrollments ON course_enrollments.course_id = activities.course_id").
		Where("course_enrollments.user_id = ?", session.UserID).
		Where("activities.user_id IS NULL OR activities.user_id = ?", session.UserID).
		Where("activities.scheduled_at >= ? AND activities.scheduled_at < ?", startOfToday, startOfTomorrow).
		Order("activities.scheduled_at ASC, activities.id ASC").
		Find(&activities).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to fetch today activities")
		return
	}

	response := make([]ActivityResponse, 0, len(activities))
	for _, a := range activities {
		description := ""
		if a.Description != nil {
			description = *a.Description
		}

		href := "#"
		if a.Href != nil && *a.Href != "" {
			href = *a.Href
		}

		response = append(response, ActivityResponse{
			ID:          a.ID,
			CourseID:    a.CourseID,
			Variant:     a.Variant,
			Category:    a.Category,
			Title:       a.Title,
			Description: description,
			Href:        href,
		})
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": response})
}

var indonesianDays = [...]string{
	"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu",
}

var indonesianMonths = [...]string{
	"", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

func formatIndonesianDate(t time.Time) string {
	return fmt.Sprintf("%s, %d %s %d",
		indonesianDays[t.Weekday()],
		t.Day(),
		indonesianMonths[t.Month()],
		t.Year(),
	)
}

func getInstructorInitials(name string) string {
	base := strings.TrimSpace(strings.Split(name, ",")[0])
	words := strings.Fields(base)
	var b strings.Builder
	for i, w := range words {
		if i >= 2 {
			break
		}
		for _, r := range w {
			b.WriteRune(unicode.ToUpper(r))
			break
		}
	}
	return b.String()
}

func formatSessionStatus(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "available":
		return "Tersedia"
	case "live":
		return "Sedang Berlangsung"
	case "scheduled":
		return "Terjadwal"
	case "completed":
		return "Selesai"
	case "cancelled":
		return "Dibatalkan"
	default:
		return status
	}
}
