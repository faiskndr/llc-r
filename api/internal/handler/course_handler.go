package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"gorm.io/gorm"

	"llc-r/api/internal/model"
)

type CourseHandler struct {
	db *gorm.DB
}

func NewCourseHandler(db *gorm.DB) *CourseHandler {
	return &CourseHandler{db: db}
}

func (h *CourseHandler) List(w http.ResponseWriter, r *http.Request) {
	var courses []model.Course
	if err := h.db.Order("id DESC").Find(&courses).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to fetch courses")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": courses})
}

func (h *CourseHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid course id")
		return
	}

	var course model.Course
	if err := h.db.Preload("Sessions").Preload("Activities").First(&course, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			WriteError(w, http.StatusNotFound, "course not found")
			return
		}
		WriteError(w, http.StatusInternalServerError, "failed to fetch course")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": course})
}

func (h *CourseHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input model.Course
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if input.Title == "" || input.InstructorName == "" {
		WriteError(w, http.StatusBadRequest, "title and instructor_name are required")
		return
	}

	if err := h.db.Create(&input).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to create course")
		return
	}

	WriteJSON(w, http.StatusCreated, map[string]any{"data": input})
}

func (h *CourseHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid course id")
		return
	}

	var existing model.Course
	if err := h.db.First(&existing, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			WriteError(w, http.StatusNotFound, "course not found")
			return
		}
		WriteError(w, http.StatusInternalServerError, "failed to fetch course")
		return
	}

	var input model.Course
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if input.CourseCode != nil {
		existing.CourseCode = input.CourseCode
	}
	if input.Title != "" {
		existing.Title = input.Title
	}
	if input.Description != nil {
		existing.Description = input.Description
	}
	if input.Category != nil {
		existing.Category = input.Category
	}
	if input.InstructorID != nil {
		existing.InstructorID = input.InstructorID
	}
	if input.InstructorName != "" {
		existing.InstructorName = input.InstructorName
	}
	if input.Status != "" {
		existing.Status = input.Status
	}
	if input.MeetingStatus != "" {
		existing.MeetingStatus = input.MeetingStatus
	}
	if input.SessionBadge != "" {
		existing.SessionBadge = input.SessionBadge
	}
	if input.AcademicPeriod != "" {
		existing.AcademicPeriod = input.AcademicPeriod
	}

	if err := h.db.Save(&existing).Error; err != nil {
		WriteError(w, http.StatusInternalServerError, "failed to update course")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{"data": existing})
}

func (h *CourseHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r.PathValue("id"))
	if err != nil {
		WriteError(w, http.StatusBadRequest, "invalid course id")
		return
	}

	result := h.db.Delete(&model.Course{}, id)
	if result.Error != nil {
		WriteError(w, http.StatusInternalServerError, "failed to delete course")
		return
	}
	if result.RowsAffected == 0 {
		WriteError(w, http.StatusNotFound, "course not found")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func parseID(raw string) (uint, error) {
	parsed, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || parsed == 0 {
		return 0, errors.New("invalid id")
	}
	return uint(parsed), nil
}

