package model

import (
	"time"

	"gorm.io/gorm"
)

type Quiz struct {
	ID               uint           `gorm:"column:id;primaryKey" json:"id"`
	CourseID         *uint          `gorm:"column:course_id;index" json:"course_id,omitempty"`
	ModuleID         *uint          `gorm:"column:module_id;index" json:"module_id,omitempty"`
	Title            string         `gorm:"column:title;size:200;not null" json:"title"`
	Description      *string        `gorm:"column:description;type:text" json:"description,omitempty"`
	Instructions     *string        `gorm:"column:instructions;type:text" json:"instructions,omitempty"`
	EstimatedMinutes int            `gorm:"column:estimated_minutes;not null;default:5" json:"estimated_minutes"`
	PassingScore     int            `gorm:"column:passing_score;not null;default:70" json:"passing_score"`
	OrderIndex       int            `gorm:"column:order_index;not null;default:1" json:"order_index"`
	IsPublished      bool           `gorm:"column:is_published;not null;default:true" json:"is_published"`
	CreatedAt        time.Time      `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"column:updated_at;not null" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	Course    *Course         `gorm:"foreignKey:CourseID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"course,omitempty"`
	Module    *LearningModule `gorm:"foreignKey:ModuleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"module,omitempty"`
	Questions []QuizQuestion  `gorm:"foreignKey:QuizID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"questions,omitempty"`
	Attempts  []QuizAttempt   `gorm:"foreignKey:QuizID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"attempts,omitempty"`
}

func (Quiz) TableName() string {
	return "quizzes"
}

type QuizQuestion struct {
	ID           uint      `gorm:"column:id;primaryKey" json:"id"`
	QuizID       uint      `gorm:"column:quiz_id;index;not null" json:"quiz_id"`
	QuestionText string    `gorm:"column:question_text;type:text;not null" json:"question_text"`
	AudioURL     *string   `gorm:"column:audio_url;size:255" json:"audio_url,omitempty"`
	Explanation  *string   `gorm:"column:explanation;type:text" json:"explanation,omitempty"`
	Points       int       `gorm:"column:points;not null;default:1" json:"points"`
	OrderIndex   int       `gorm:"column:order_index;not null;default:1" json:"order_index"`
	CreatedAt    time.Time `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;not null" json:"updated_at"`

	Quiz    *Quiz        `gorm:"foreignKey:QuizID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"quiz,omitempty"`
	Options []QuizOption `gorm:"foreignKey:QuestionID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"options,omitempty"`
}

func (QuizQuestion) TableName() string {
	return "quiz_questions"
}

type QuizOption struct {
	ID          uint   `gorm:"column:id;primaryKey" json:"id"`
	QuestionID  uint   `gorm:"column:question_id;index;not null" json:"question_id"`
	OptionLabel string `gorm:"column:option_label;size:10;not null" json:"option_label"`
	OptionText  string `gorm:"column:option_text;type:text;not null" json:"option_text"`
	IsCorrect   bool   `gorm:"column:is_correct;not null;default:false" json:"is_correct"`
	OrderIndex  int    `gorm:"column:order_index;not null;default:1" json:"order_index"`

	Question *QuizQuestion `gorm:"foreignKey:QuestionID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"question,omitempty"`
}

func (QuizOption) TableName() string {
	return "quiz_options"
}

type QuizAttempt struct {
	ID             uint       `gorm:"column:id;primaryKey" json:"id"`
	UserID         uint       `gorm:"column:user_id;index:idx_quiz_attempts_user_quiz;not null" json:"user_id"`
	QuizID         uint       `gorm:"column:quiz_id;index:idx_quiz_attempts_user_quiz;not null" json:"quiz_id"`
	Status         string     `gorm:"column:status;size:30;index:idx_quiz_attempts_user_quiz;not null;default:in_progress" json:"status"`
	Score          *float64   `gorm:"column:score;type:decimal(5,2)" json:"score,omitempty"`
	CorrectCount   int        `gorm:"column:correct_count;not null;default:0" json:"correct_count"`
	WrongCount     int        `gorm:"column:wrong_count;not null;default:0" json:"wrong_count"`
	TotalQuestions int        `gorm:"column:total_questions;not null;default:0" json:"total_questions"`
	IsPassed       bool       `gorm:"column:is_passed;not null;default:false" json:"is_passed"`
	StartedAt      time.Time  `gorm:"column:started_at;not null" json:"started_at"`
	SubmittedAt    *time.Time `gorm:"column:submitted_at" json:"submitted_at,omitempty"`
	CreatedAt      time.Time  `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;not null" json:"updated_at"`

	User    *User               `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user,omitempty"`
	Quiz    *Quiz               `gorm:"foreignKey:QuizID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"quiz,omitempty"`
	Answers []QuizAttemptAnswer `gorm:"foreignKey:AttemptID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"answers,omitempty"`
}

func (QuizAttempt) TableName() string {
	return "quiz_attempts"
}

type QuizAttemptAnswer struct {
	ID               uint      `gorm:"column:id;primaryKey" json:"id"`
	AttemptID        uint      `gorm:"column:attempt_id;uniqueIndex:uq_quiz_attempt_answers_attempt_question;not null" json:"attempt_id"`
	QuestionID       uint      `gorm:"column:question_id;uniqueIndex:uq_quiz_attempt_answers_attempt_question;not null" json:"question_id"`
	SelectedOptionID *uint     `gorm:"column:selected_option_id;index" json:"selected_option_id,omitempty"`
	IsCorrect        bool      `gorm:"column:is_correct;not null;default:false" json:"is_correct"`
	AnsweredAt       time.Time `gorm:"column:answered_at;not null" json:"answered_at"`

	Attempt        *QuizAttempt  `gorm:"foreignKey:AttemptID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"attempt,omitempty"`
	Question       *QuizQuestion `gorm:"foreignKey:QuestionID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"question,omitempty"`
	SelectedOption *QuizOption   `gorm:"foreignKey:SelectedOptionID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"selected_option,omitempty"`
}

func (QuizAttemptAnswer) TableName() string {
	return "quiz_attempt_answers"
}
