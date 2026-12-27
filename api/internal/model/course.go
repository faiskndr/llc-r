package model

import (
	"time"

	"gorm.io/gorm"
)

type Course struct {
	ID             uint           `gorm:"column:id;primaryKey" json:"id"`
	CourseCode     *string        `gorm:"column:course_code;size:50;uniqueIndex" json:"course_code,omitempty"`
	Title          string         `gorm:"column:title;size:200;not null" json:"title"`
	Description    *string        `gorm:"column:description;type:text" json:"description,omitempty"`
	Category       *string        `gorm:"column:category;size:100" json:"category,omitempty"`
	InstructorID   *uint          `gorm:"column:instructor_id;index" json:"instructor_id,omitempty"`
	InstructorName string         `gorm:"column:instructor_name;size:150;not null" json:"instructor_name"`
	Status         string         `gorm:"column:status;size:60;not null;default:ongoing" json:"status"`
	MeetingStatus  string         `gorm:"column:meeting_status;size:100;not null;default:Sesi Tatap Muka Aktif" json:"meeting_status"`
	SessionBadge   string         `gorm:"column:session_badge;size:80;not null;default:Tatap Muka Aktif" json:"session_badge"`
	AcademicPeriod string         `gorm:"column:academic_period;size:50;default:2024/2025" json:"academic_period"`
	CreatedAt      time.Time      `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt      time.Time      `gorm:"column:updated_at;not null" json:"updated_at"`
	DeletedAt      gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	Instructor  *User              `gorm:"foreignKey:InstructorID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"instructor,omitempty"`
	Enrollments []CourseEnrollment `gorm:"foreignKey:CourseID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"enrollments,omitempty"`
	Sessions    []ClassSession     `gorm:"foreignKey:CourseID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"sessions,omitempty"`
	Modules     []LearningModule   `gorm:"foreignKey:CourseID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"modules,omitempty"`
	Quizzes     []Quiz             `gorm:"foreignKey:CourseID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"quizzes,omitempty"`
	Activities  []Activity         `gorm:"foreignKey:CourseID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"activities,omitempty"`
}

func (Course) TableName() string {
	return "courses"
}

type CourseEnrollment struct {
	ID               uint       `gorm:"column:id;primaryKey" json:"id"`
	UserID           uint       `gorm:"column:user_id;uniqueIndex:uq_course_enrollments_user_course;not null" json:"user_id"`
	CourseID         uint       `gorm:"column:course_id;uniqueIndex:uq_course_enrollments_user_course;not null" json:"course_id"`
	EnrollmentStatus string     `gorm:"column:enrollment_status;size:30;not null;default:active" json:"enrollment_status"`
	EnrolledAt       time.Time  `gorm:"column:enrolled_at;not null" json:"enrolled_at"`
	CompletedAt      *time.Time `gorm:"column:completed_at" json:"completed_at,omitempty"`
	CreatedAt        time.Time  `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt        time.Time  `gorm:"column:updated_at;not null" json:"updated_at"`

	User   *User   `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user,omitempty"`
	Course *Course `gorm:"foreignKey:CourseID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"course,omitempty"`
}

func (CourseEnrollment) TableName() string {
	return "course_enrollments"
}
