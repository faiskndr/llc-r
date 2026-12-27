package model

import (
	"time"

	"gorm.io/gorm"
)

type LearningModule struct {
	ID            uint           `gorm:"column:id;primaryKey" json:"id"`
	CourseID      *uint          `gorm:"column:course_id;index:idx_learning_modules_course_order" json:"course_id,omitempty"`
	Title         string         `gorm:"column:title;size:200;not null" json:"title"`
	Description   *string        `gorm:"column:description;type:text" json:"description,omitempty"`
	TopicCategory *string        `gorm:"column:topic_category;size:100" json:"topic_category,omitempty"`
	OrderIndex    int            `gorm:"column:order_index;index:idx_learning_modules_course_order;not null;default:1" json:"order_index"`
	IsPublished   bool           `gorm:"column:is_published;not null;default:true" json:"is_published"`
	CreatedAt     time.Time      `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt     time.Time      `gorm:"column:updated_at;not null" json:"updated_at"`
	DeletedAt     gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	Course  *Course      `gorm:"foreignKey:CourseID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"course,omitempty"`
	Units   []LessonUnit `gorm:"foreignKey:ModuleID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"units,omitempty"`
	Quizzes []Quiz       `gorm:"foreignKey:ModuleID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"quizzes,omitempty"`
}

func (LearningModule) TableName() string {
	return "learning_modules"
}

type LessonUnit struct {
	ID               uint           `gorm:"column:id;primaryKey" json:"id"`
	ModuleID         uint           `gorm:"column:module_id;index:idx_lesson_units_module_order;not null" json:"module_id"`
	Title            string         `gorm:"column:title;size:200;not null" json:"title"`
	Summary          *string        `gorm:"column:summary;size:255" json:"summary,omitempty"`
	ContentBody      *string        `gorm:"column:content_body;type:text" json:"content_body,omitempty"`
	EstimatedMinutes int            `gorm:"column:estimated_minutes;not null;default:4" json:"estimated_minutes"`
	OrderIndex       int            `gorm:"column:order_index;index:idx_lesson_units_module_order;not null;default:1" json:"order_index"`
	IsPublished      bool           `gorm:"column:is_published;not null;default:true" json:"is_published"`
	CreatedAt        time.Time      `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt        time.Time      `gorm:"column:updated_at;not null" json:"updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`

	Module          *LearningModule    `gorm:"foreignKey:ModuleID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"module,omitempty"`
	VocabularyItems []VocabularyItem   `gorm:"foreignKey:UnitID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"vocabulary_items,omitempty"`
	UserProgress    []UserUnitProgress `gorm:"foreignKey:UnitID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user_progress,omitempty"`
	Bookmarks       []Bookmark         `gorm:"foreignKey:UnitID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"bookmarks,omitempty"`
}

func (LessonUnit) TableName() string {
	return "lesson_units"
}

type VocabularyItem struct {
	ID              uint      `gorm:"column:id;primaryKey" json:"id"`
	UnitID          uint      `gorm:"column:unit_id;index:idx_vocabulary_items_unit_order;not null" json:"unit_id"`
	Phrase          string    `gorm:"column:phrase;size:255;not null" json:"phrase"`
	Translation     string    `gorm:"column:translation;size:255;not null" json:"translation"`
	Phonetic        *string   `gorm:"column:phonetic;size:150" json:"phonetic,omitempty"`
	ExampleSentence *string   `gorm:"column:example_sentence;type:text" json:"example_sentence,omitempty"`
	AudioURL        *string   `gorm:"column:audio_url;size:255" json:"audio_url,omitempty"`
	OrderIndex      int       `gorm:"column:order_index;index:idx_vocabulary_items_unit_order;not null;default:1" json:"order_index"`
	CreatedAt       time.Time `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at;not null" json:"updated_at"`

	Unit *LessonUnit `gorm:"foreignKey:UnitID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"unit,omitempty"`
}

func (VocabularyItem) TableName() string {
	return "vocabulary_items"
}

type UserUnitProgress struct {
	ID              uint       `gorm:"column:id;primaryKey" json:"id"`
	UserID          uint       `gorm:"column:user_id;uniqueIndex:uq_user_unit_progress_user_unit;index:idx_user_unit_progress_user_last;not null" json:"user_id"`
	UnitID          uint       `gorm:"column:unit_id;uniqueIndex:uq_user_unit_progress_user_unit;not null" json:"unit_id"`
	Status          string     `gorm:"column:status;size:30;not null;default:not_started" json:"status"`
	ProgressPercent int        `gorm:"column:progress_percent;not null;default:0" json:"progress_percent"`
	CompletedAt     *time.Time `gorm:"column:completed_at" json:"completed_at,omitempty"`
	LastAccessedAt  *time.Time `gorm:"column:last_accessed_at;index:idx_user_unit_progress_user_last" json:"last_accessed_at,omitempty"`
	CreatedAt       time.Time  `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at;not null" json:"updated_at"`

	User *User       `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user,omitempty"`
	Unit *LessonUnit `gorm:"foreignKey:UnitID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"unit,omitempty"`
}

func (UserUnitProgress) TableName() string {
	return "user_unit_progress"
}

type UserVocabularyMastery struct {
	ID               uint       `gorm:"column:id;primaryKey" json:"id"`
	UserID           uint       `gorm:"column:user_id;uniqueIndex:uq_user_vocab_mastery_user_item;not null" json:"user_id"`
	VocabularyItemID uint       `gorm:"column:vocabulary_item_id;uniqueIndex:uq_user_vocab_mastery_user_item;not null" json:"vocabulary_item_id"`
	IsUnderstood     bool       `gorm:"column:is_understood;not null;default:false" json:"is_understood"`
	UnderstoodAt     *time.Time `gorm:"column:understood_at" json:"understood_at,omitempty"`
	UpdatedAt        time.Time  `gorm:"column:updated_at;not null" json:"updated_at"`

	User           *User           `gorm:"foreignKey:UserID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"user,omitempty"`
	VocabularyItem *VocabularyItem `gorm:"foreignKey:VocabularyItemID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE" json:"vocabulary_item,omitempty"`
}

func (UserVocabularyMastery) TableName() string {
	return "user_vocabulary_mastery"
}
