package model

import (
	"time"

	"gorm.io/gorm"
)

type Activity struct {
	ID            uint           `gorm:"column:id;primaryKey" json:"id"`
	CourseID      uint           `gorm:"column:course_id;index:idx_activities_course_scheduled;not null" json:"course_id"`
	UserID        *uint          `gorm:"column:user_id;index" json:"user_id,omitempty"`
	Variant       string         `gorm:"column:variant;size:30;not null;default:live" json:"variant"` // live, learning, evaluation
	Category      string         `gorm:"column:category;size:150;not null" json:"category"`
	Title         string         `gorm:"column:title;size:200;not null" json:"title"`
	Description   *string        `gorm:"column:description;size:255" json:"description,omitempty"`
	ReferenceType *string        `gorm:"column:reference_type;size:30" json:"reference_type,omitempty"` // session, unit, quiz
	ReferenceID   *uint          `gorm:"column:reference_id" json:"reference_id,omitempty"`
	Href          *string        `gorm:"column:href;size:255" json:"href,omitempty"`
	ScheduledAt   *time.Time     `gorm:"column:scheduled_at;index:idx_activities_course_scheduled" json:"scheduled_at,omitempty"`
	CreatedAt     time.Time      `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt     time.Time      `gorm:"column:updated_at;not null" json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	Course *Course `gorm:"foreignKey:CourseID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"course,omitempty"`
	User   *User   `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user,omitempty"`
}

func (Activity) TableName() string {
	return "activities"
}
