package model

import (
	"time"

	"gorm.io/gorm"
)

type ClassSession struct {
	ID             uint           `gorm:"column:id;primaryKey" json:"id"`
	CourseID       uint           `gorm:"column:course_id;index:idx_class_sessions_course_start;not null" json:"course_id"`
	Category       string         `gorm:"column:category;size:150;not null" json:"category"`
	Title          string         `gorm:"column:title;size:200;not null" json:"title"`
	InstructorName string         `gorm:"column:instructor_name;size:150;not null" json:"instructor_name"`
	InstructorRole string         `gorm:"column:instructor_role;size:100;default:Instruktur Pengajar" json:"instructor_role"`
	MeetingInfo    *string        `gorm:"column:meeting_info;size:255" json:"meeting_info,omitempty"`
	MeetingURL     *string        `gorm:"column:meeting_url;size:255" json:"meeting_url,omitempty"`
	Status         string         `gorm:"column:status;size:50;not null;default:available" json:"status"`
	StartTime      time.Time      `gorm:"column:start_time;index:idx_class_sessions_course_start;not null" json:"start_time"`
	EndTime        time.Time      `gorm:"column:end_time;not null" json:"end_time"`
	CreatedAt      time.Time      `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at;not null" json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	Course *Course `gorm:"foreignKey:CourseID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"course,omitempty"`
}

func (ClassSession) TableName() string {
	return "class_sessions"
}
