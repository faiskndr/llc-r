package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID                 uint           `gorm:"column:id;primaryKey" json:"id"`
	StudentCode        *string        `gorm:"column:student_code;size:50;uniqueIndex" json:"student_code,omitempty"`
	FullName           string         `gorm:"column:full_name;size:150;not null" json:"full_name"`
	Email              string         `gorm:"column:email;size:150;uniqueIndex;not null" json:"email"`
	PasswordHash       *string        `gorm:"column:password_hash;size:255" json:"-"`
	AuthProvider       string         `gorm:"column:auth_provider;size:30;not null;default:credentials" json:"auth_provider"`
	GoogleSub          *string        `gorm:"column:google_sub;size:255;uniqueIndex" json:"-"`
	Role               string         `gorm:"column:role;size:30;not null;default:student" json:"role"`
	AvatarURL          *string        `gorm:"column:avatar_url;size:255" json:"avatar_url,omitempty"`
	Status             string         `gorm:"column:status;size:30;not null;default:active" json:"status"`
	SemesterLabel      string         `gorm:"column:semester_label;size:100;default:Semester Ganjil" json:"semester_label"`
	LevelLabel         string         `gorm:"column:level_label;size:100;default:Tingkat Lanjutan" json:"level_label"`
	AcademicPeriod     string         `gorm:"column:academic_period;size:50;default:2024/2025" json:"academic_period"`
	LearningStreakDays int            `gorm:"column:learning_streak_days;not null;default:0" json:"learning_streak_days"`
	LastLoginAt        *time.Time     `gorm:"column:last_login_at" json:"last_login_at,omitempty"`
	CreatedAt          time.Time      `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"column:updated_at;not null" json:"updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	Sessions          []UserSession           `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"sessions,omitempty"`
	Enrollments       []CourseEnrollment      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"enrollments,omitempty"`
	UnitProgress      []UserUnitProgress      `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"unit_progress,omitempty"`
	VocabularyMastery []UserVocabularyMastery `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"vocabulary_mastery,omitempty"`
	QuizAttempts      []QuizAttempt           `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"quiz_attempts,omitempty"`
	Bookmarks         []Bookmark              `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"bookmarks,omitempty"`
	Notifications     []Notification          `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"notifications,omitempty"`
}

func (User) TableName() string {
	return "users"
}

type UserSession struct {
	ID               uint       `gorm:"column:id;primaryKey" json:"id"`
	UserID           uint       `gorm:"column:user_id;index:idx_user_sessions_user_id;not null" json:"user_id"`
	RefreshTokenHash string     `gorm:"column:refresh_token_hash;size:255;uniqueIndex;not null" json:"-"`
	RememberMe       bool       `gorm:"column:remember_me;not null;default:false" json:"remember_me"`
	UserAgent        *string    `gorm:"column:user_agent;size:255" json:"user_agent,omitempty"`
	IPAddress        *string    `gorm:"column:ip_address;size:45" json:"ip_address,omitempty"`
	ExpiresAt        time.Time  `gorm:"column:expires_at;not null" json:"expires_at"`
	RevokedAt        *time.Time `gorm:"column:revoked_at" json:"revoked_at,omitempty"`
	CreatedAt        time.Time  `gorm:"column:created_at;not null" json:"created_at"`

	User *User `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user,omitempty"`
}

func (UserSession) TableName() string {
	return "user_sessions"
}
