package database

import (
	"fmt"

	"gorm.io/gorm"

	"llc-r/api/internal/model"
)

// Migrate runs GORM AutoMigrate for all registered tables in dependency order.
func Migrate(db *gorm.DB) error {
	models := []any{
		&model.User{},
		&model.UserSession{},
		&model.Course{},
		&model.CourseEnrollment{},
		&model.ClassSession{},
		&model.LearningModule{},
		&model.LessonUnit{},
		&model.VocabularyItem{},
		&model.UserUnitProgress{},
		&model.UserVocabularyMastery{},
		&model.Quiz{},
		&model.QuizQuestion{},
		&model.QuizOption{},
		&model.QuizAttempt{},
		&model.QuizAttemptAnswer{},
		&model.Bookmark{},
		&model.Activity{},
		&model.Notification{},
	}

	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("failed to migrate tables: %w", err)
	}

	// Clean up legacy columns from the initial courses table schema if present.
	legacyCourseColumns := []string{
		"instructor",
		"materials_count",
		"completed_materials",
		"quizzes_count",
	}
	for _, col := range legacyCourseColumns {
		if db.Migrator().HasColumn(&model.Course{}, col) {
			if err := db.Migrator().DropColumn(&model.Course{}, col); err != nil {
				return fmt.Errorf("failed to drop legacy courses.%s column: %w", col, err)
			}
		}
	}

	return nil
}
