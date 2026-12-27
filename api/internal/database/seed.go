package database

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"gorm.io/gorm"

	"llc-r/api/internal/model"
)

func strPtr(s string) *string {
	return &s
}

func uintPtr(v uint) *uint {
	return &v
}

func timePtr(t time.Time) *time.Time {
	return &t
}

func hashDevPassword(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return "sha256:" + hex.EncodeToString(sum[:])
}

// Seed populates idempotent dummy data for student users and dashboard courses.
func Seed(db *gorm.DB) error {
	return db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		todayStart := time.Date(now.Year(), now.Month(), now.Day(), 14, 0, 0, 0, now.Location())
		todayEnd := todayStart.Add(90 * time.Minute)
		upcomingStart := time.Date(now.Year(), now.Month(), now.Day()+2, 10, 0, 0, 0, now.Location())
		upcomingEnd := upcomingStart.Add(90 * time.Minute)

		// 1. Seed student users
		students := []model.User{
			{
				StudentCode:        strPtr("ET-2025-001"),
				FullName:           "Siti Rahma",
				Email:              "siti.rahma@email.com",
				PasswordHash:       strPtr(hashDevPassword("password123")),
				AuthProvider:       "credentials",
				Role:               "student",
				AvatarURL:          strPtr("https://i.pravatar.cc/100?img=47"),
				Status:             "active",
				SemesterLabel:      "Semester Ganjil",
				LevelLabel:         "Tingkat Lanjutan",
				AcademicPeriod:     "2024/2025",
				LearningStreakDays: 7,
				LastLoginAt:        timePtr(now.Add(-2 * time.Hour)),
			},
			{
				StudentCode:        strPtr("ET-2025-002"),
				FullName:           "Budi Santoso",
				Email:              "budi.santoso@email.com",
				PasswordHash:       strPtr(hashDevPassword("password123")),
				AuthProvider:       "credentials",
				Role:               "student",
				AvatarURL:          strPtr("https://i.pravatar.cc/100?img=12"),
				Status:             "active",
				SemesterLabel:      "Semester Ganjil",
				LevelLabel:         "Tingkat Dasar",
				AcademicPeriod:     "2024/2025",
				LearningStreakDays: 4,
				LastLoginAt:        timePtr(now.Add(-24 * time.Hour)),
			},
		}

		for i := range students {
			if err := tx.Where(model.User{Email: students[i].Email}).FirstOrCreate(&students[i]).Error; err != nil {
				return fmt.Errorf("seed user %s: %w", students[i].Email, err)
			}
		}

		primaryStudent := students[0]

		// 2. Seed dashboard courses
		courses := []model.Course{
			{
				CourseCode:     strPtr("ENG-101"),
				Title:          "Bahasa Inggris Komunikasi Terapan",
				Description:    strPtr("Kelas komunikasi praktis sehari-hari untuk percakapan, perjalanan, dan interaksi sosial."),
				Category:       strPtr("Bahasa Inggris"),
				InstructorName: "Dr. Danang Wijaya, M.Hum.",
				Status:         "Sedang Berlangsung",
				MeetingStatus:  "Sesi Tatap Muka Aktif",
				SessionBadge:   "Tatap Muka Aktif",
				AcademicPeriod: "2024/2025",
			},
			{
				CourseCode:     strPtr("BIZ-201"),
				Title:          "Korespondensi Email & Dokumen Bisnis",
				Description:    strPtr("Panduan menyusun email profesional, surat penawaran resmi, dan laporan kerja terstruktur."),
				Category:       strPtr("Komunikasi Bisnis"),
				InstructorName: "Sarah Danastri, S.Hum.",
				Status:         "Sedang Berlangsung",
				MeetingStatus:  "Sesi Tatap Muka Aktif",
				SessionBadge:   "Tatap Muka Aktif",
				AcademicPeriod: "2024/2025",
			},
		}

		for i := range courses {
			if err := tx.Where("course_code = ?", *courses[i].CourseCode).FirstOrCreate(&courses[i]).Error; err != nil {
				return fmt.Errorf("seed course %s: %w", *courses[i].CourseCode, err)
			}
		}

		engCourse := courses[0]
		bizCourse := courses[1]

		// 3. Seed enrollments for students
		for _, student := range students {
			for _, course := range courses {
				enrollment := model.CourseEnrollment{
					UserID:           student.ID,
					CourseID:         course.ID,
					EnrollmentStatus: "active",
					EnrolledAt:       now.AddDate(0, -1, 0),
				}
				if err := tx.Where(model.CourseEnrollment{
					UserID:   student.ID,
					CourseID: course.ID,
				}).FirstOrCreate(&enrollment).Error; err != nil {
					return fmt.Errorf("seed enrollment user=%d course=%d: %w", student.ID, course.ID, err)
				}
			}
		}

		// 4. Seed class sessions for Dashboard "Jadwal Kelas Terdekat"
		sessions := []model.ClassSession{
			{
				CourseID:       engCourse.ID,
				Category:       "BAHASA INGGRIS KOMUNIKASI TERAPAN",
				Title:          "Praktik Percakapan: Memesan Makanan & Reservasi Restoran",
				InstructorName: "Bima Satria, M.Pd",
				InstructorRole: "Instruktur Pengajar",
				MeetingInfo:    strPtr("Zoom Meeting (Ruang Kelas 02 • Tautan Aktif)"),
				MeetingURL:     strPtr("https://zoom.us/j/edukasi-terbuka-02"),
				Status:         "live",
				StartTime:      todayStart,
				EndTime:        todayEnd,
			},
			{
				CourseID:       bizCourse.ID,
				Category:       "KORESPONDENSI EMAIL & DOKUMEN BISNIS",
				Title:          "Struktur Penulisan Surat Penawaran Resmi",
				InstructorName: "Sarah Danastri, S.Hum.",
				InstructorRole: "Instruktur Pengajar",
				MeetingInfo:    strPtr("Google Meet (Ruang Kelas 05)"),
				MeetingURL:     strPtr("https://meet.google.com/edukasi-terbuka-05"),
				Status:         "available",
				StartTime:      upcomingStart,
				EndTime:        upcomingEnd,
			},
		}

		for i := range sessions {
			if err := tx.Where(model.ClassSession{
				CourseID: sessions[i].CourseID,
				Title:    sessions[i].Title,
			}).FirstOrCreate(&sessions[i]).Error; err != nil {
				return fmt.Errorf("seed class_session %s: %w", sessions[i].Title, err)
			}
		}

		// 5. Seed learning modules, lesson units, and student unit progress (for course progress bars)
		type moduleSeed struct {
			courseID       uint
			title          string
			topic          string
			orderIndex     int
			unitTitles     []string
			completedUnits int
		}

		moduleSeeds := []moduleSeed{
			{
				courseID:   engCourse.ID,
				title:      "Modul 1: Salam dan Perkenalan",
				topic:      "Percakapan Dasar",
				orderIndex: 1,
				unitTitles: []string{
					"Unit 1: Sapaan & Basa-basi",
					"Unit 2: Memperkenalkan Diri & Profesi",
					"Unit 3: Menanyakan Kabar dengan Sopan",
					"Unit 4: Etika Perkenalan Formal",
				},
				completedUnits: 4,
			},
			{
				courseID:   engCourse.ID,
				title:      "Modul 2: Kosakata Sehari-hari",
				topic:      "Kehidupan Harian",
				orderIndex: 2,
				unitTitles: []string{
					"Unit 1: Aktivitas Pagi & Rutinitas",
					"Unit 2: Transaksi di Toko",
					"Unit 3: Menanyakan Arah & Tempat Umum",
					"Unit 4: Memesan Makanan di Kafe & Restoran",
				},
				completedUnits: 3,
			},
			{
				courseID:   bizCourse.ID,
				title:      "Modul 1: Dasar Korespondensi Profesional",
				topic:      "Email Bisnis",
				orderIndex: 1,
				unitTitles: []string{
					"Unit 1: Struktur Subjek & Salam Pembuka",
					"Unit 2: Menyampaikan Tujuan secara Ringkas",
					"Unit 3: Penutup & Tanda Tangan Email",
					"Unit 4: Menulis Surat Penawaran Resmi",
				},
				completedUnits: 2,
			},
		}

		for _, ms := range moduleSeeds {
			mod := model.LearningModule{
				CourseID:      uintPtr(ms.courseID),
				Title:         ms.title,
				TopicCategory: strPtr(ms.topic),
				OrderIndex:    ms.orderIndex,
				IsPublished:   true,
			}
			if err := tx.Where("course_id = ? AND title = ?", ms.courseID, ms.title).FirstOrCreate(&mod).Error; err != nil {
				return fmt.Errorf("seed module %s: %w", ms.title, err)
			}

			for idx, unitTitle := range ms.unitTitles {
				unit := model.LessonUnit{
					ModuleID:         mod.ID,
					Title:            unitTitle,
					Summary:          strPtr("Materi micro-learning singkat berdurasi 4 menit."),
					EstimatedMinutes: 4,
					OrderIndex:       idx + 1,
					IsPublished:      true,
				}
				if err := tx.Where(model.LessonUnit{
					ModuleID: mod.ID,
					Title:    unitTitle,
				}).FirstOrCreate(&unit).Error; err != nil {
					return fmt.Errorf("seed unit %s: %w", unitTitle, err)
				}

				status := "not_started"
				percent := 0
				var completedAt *time.Time
				var lastAccessed *time.Time

				if idx < ms.completedUnits {
					status = "completed"
					percent = 100
					completedAt = timePtr(now.AddDate(0, 0, -(ms.completedUnits - idx)))
					lastAccessed = completedAt
				} else if idx == ms.completedUnits {
					status = "in_progress"
					percent = 65
					lastAccessed = timePtr(now.Add(-1 * time.Hour))
				}

				progress := model.UserUnitProgress{
					UserID:          primaryStudent.ID,
					UnitID:          unit.ID,
					Status:          status,
					ProgressPercent: percent,
					CompletedAt:     completedAt,
					LastAccessedAt:  lastAccessed,
				}
				if err := tx.Where(model.UserUnitProgress{
					UserID: primaryStudent.ID,
					UnitID: unit.ID,
				}).FirstOrCreate(&progress).Error; err != nil {
					return fmt.Errorf("seed unit progress user=%d unit=%d: %w", primaryStudent.ID, unit.ID, err)
				}
			}
		}

		// 6. Seed quizzes per course (for quiz count stats on Dashboard course cards)
		quizzes := []model.Quiz{
			{
				CourseID:         uintPtr(engCourse.ID),
				Title:            "Kuis Evaluasi 1: Sapaan & Perkenalan",
				Description:      strPtr("Evaluasi pemahaman ungkapan salam formal dan informal."),
				EstimatedMinutes: 5,
				PassingScore:     70,
				OrderIndex:       1,
				IsPublished:      true,
			},
			{
				CourseID:         uintPtr(engCourse.ID),
				Title:            "Kuis Evaluasi 2: Kosakata Sehari-hari",
				Description:      strPtr("Latihan kosakata transaksi, arah, dan pemesanan makanan."),
				EstimatedMinutes: 5,
				PassingScore:     70,
				OrderIndex:       2,
				IsPublished:      true,
			},
			{
				CourseID:         uintPtr(bizCourse.ID),
				Title:            "Kuis Evaluasi 1: Etika Email Profesional",
				Description:      strPtr("Uji pemahaman struktur email kerja yang efektif."),
				EstimatedMinutes: 5,
				PassingScore:     70,
				OrderIndex:       1,
				IsPublished:      true,
			},
		}

		for i := range quizzes {
			if err := tx.Where("course_id = ? AND title = ?", *quizzes[i].CourseID, quizzes[i].Title).FirstOrCreate(&quizzes[i]).Error; err != nil {
				return fmt.Errorf("seed quiz %s: %w", quizzes[i].Title, err)
			}
		}

		// 7. Seed Dashboard activities ("Aktivitas Kelas Hari Ini")
		activities := []model.Activity{
			{
				CourseID:      engCourse.ID,
				UserID:        uintPtr(primaryStudent.ID),
				Variant:       "live",
				Category:      engCourse.Title,
				Title:         "Sesi Live: Praktik Percakapan Tatap Muka",
				Description:   strPtr("Jam 14:00 WIB • Sesi Interaktif Wajib"),
				ReferenceType: strPtr("session"),
				ReferenceID:   uintPtr(sessions[0].ID),
				Href:          strPtr("/sessions/1"),
				ScheduledAt:   timePtr(todayStart),
			},
			{
				CourseID:      engCourse.ID,
				UserID:        uintPtr(primaryStudent.ID),
				Variant:       "learning",
				Category:      engCourse.Title,
				Title:         "Lanjutkan Unit 4: Memesan Makanan di Kafe & Restoran",
				Description:   strPtr("Progres 65% • Estimasi ~4 Menit"),
				ReferenceType: strPtr("unit"),
				Href:          strPtr("/lessons/4"),
				ScheduledAt:   timePtr(now),
			},
			{
				CourseID:      bizCourse.ID,
				UserID:        uintPtr(primaryStudent.ID),
				Variant:       "evaluation",
				Category:      bizCourse.Title,
				Title:         "Kuis Evaluasi 1: Etika Email Profesional",
				Description:   strPtr("Estimasi ~5 Menit • Batas Lulus 70"),
				ReferenceType: strPtr("quiz"),
				ReferenceID:   uintPtr(quizzes[2].ID),
				Href:          strPtr("/quizzes/3"),
				ScheduledAt:   timePtr(now.Add(3 * time.Hour)),
			},
		}

		for i := range activities {
			if err := tx.Where(model.Activity{
				CourseID: activities[i].CourseID,
				Title:    activities[i].Title,
			}).FirstOrCreate(&activities[i]).Error; err != nil {
				return fmt.Errorf("seed activity %s: %w", activities[i].Title, err)
			}
		}

		// 8. Seed initial notification for TopNavbar
		notification := model.Notification{
			UserID:    primaryStudent.ID,
			Title:     "Sesi Live Hari Ini",
			Message:   "Kelas Praktik Percakapan dimulai pukul 14:00 WIB.",
			TargetURL: strPtr("/sessions/1"),
			IsRead:    false,
		}
		if err := tx.Where(model.Notification{
			UserID: notification.UserID,
			Title:  notification.Title,
		}).FirstOrCreate(&notification).Error; err != nil {
			return fmt.Errorf("seed notification: %w", err)
		}

		return nil
	})
}
