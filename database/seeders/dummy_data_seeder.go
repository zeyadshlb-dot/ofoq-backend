package seeders

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/models"
)

type DummyDataSeeder struct{}

// Signature The name and signature of the seeder.
func (s *DummyDataSeeder) Signature() string {
	return "DummyDataSeeder"
}

// Run executes the seeder logic.
func (s *DummyDataSeeder) Run() error {
	log.Println("🌱 Seeding dummy data...")

	// 1. Create Instructor
	password, _ := facades.Hash().Make("12345678")
	instructor := models.Instructor{
		Phone:      "01012345678",
		Password:   password,
		Name:       "Dr. Ahmed Zewail",
		Email:      "ahmed@example.com",
		NationalID: "29001010101010",
		Bio:        "Expert in Physics & Chemistry",
		Status:     "active",
	}
	facades.Orm().Query().FirstOrCreate(&instructor, models.Instructor{Phone: "01012345678"})

	// 2. Create Instructor Wallet
	wallet := models.InstructorWallet{
		InstructorID:  instructor.ID,
		Balance:       5000,
		FrozenBalance: 0,
		TotalSpent:    0,
	}
	facades.Orm().Query().FirstOrCreate(&wallet, models.InstructorWallet{InstructorID: instructor.ID})

	// 3. Create Tenant
	tenant := models.Tenant{
		InstructorID: instructor.ID,
		Name:         "Zewail Academy",
		Slug:         "zewail-academy",
		CustomDomain: "zewail-academy.com",
		Status:       "active",
	}
	facades.Orm().Query().FirstOrCreate(&tenant, models.Tenant{Slug: "zewail-academy"})

	// 4. Create Educational Stages
	stages := []models.EducationalStage{
		{TenantID: tenant.ID, Name: "الصف الأول الثانوي", ShortDescription: "منهج أولى ثانوي", OrderIndex: 1},
		{TenantID: tenant.ID, Name: "الصف الثاني الثانوي", ShortDescription: "منهج تانية ثانوي", OrderIndex: 2},
		{TenantID: tenant.ID, Name: "الصف الثالث الثانوي", ShortDescription: "منهج تالتة ثانوي", OrderIndex: 3},
	}
	for _, stage := range stages {
		facades.Orm().Query().FirstOrCreate(&stage, models.EducationalStage{TenantID: tenant.ID, Name: stage.Name})
	}

	// Fetch a stage to link courses
	var targetStage models.EducationalStage
	facades.Orm().Query().Where("tenant_id = ? AND name = ?", tenant.ID, "الصف الثالث الثانوي").First(&targetStage)

	// 5. Create Students
	studentPass, _ := facades.Hash().Make("student123")
	student1 := models.Student{
		TenantID: tenant.ID,
		Name:     "Zeyad Ali",
		Phone:    "01111111111",
		Password: studentPass,
		Status:   "active",
	}
	facades.Orm().Query().FirstOrCreate(&student1, models.Student{Phone: "01111111111"})

	// 6. Create Course
	course := models.Course{
		TenantID:           tenant.ID,
		EducationalStageID: targetStage.ID,
		Title:              "الفيزياء الحديثة المتقدمة",
		Description:        "كورس شامل في الفيزياء الحديثة للثانوية العامة مع امتحانات وتطبيقات.",
		PricingType:        "paid",
		Price:              500.0,
		DiscountPrice:      400.0,
		Status:             "active",
	}
	facades.Orm().Query().FirstOrCreate(&course, models.Course{Title: "الفيزياء الحديثة المتقدمة"})

	// 7. Course Chapters
	chapter1 := models.CourseChapter{
		CourseID:    course.ID,
		Title:       "الفصل الأول: ميكانيكا الكم",
		Description: "مقدمة في ميكانيكا الكم وإشعاع الجسم الأسود",
		OrderIndex:  1,
	}
	facades.Orm().Query().FirstOrCreate(&chapter1, models.CourseChapter{CourseID: course.ID, Title: chapter1.Title})

	// 8. Course Exam
	exam := models.Exam{
		TenantID:         tenant.ID,
		Title:            "امتحان ميكانيكا الكم الشامل",
		Description:      "امتحان على الباب الأول بأكمله",
		DurationMinutes:  60,
		MaxAttempts:      3,
		PassingScore:     50.0,
		ShuffleOptions:   true,
		ShuffleQuestions: true,
	}
	facades.Orm().Query().FirstOrCreate(&exam, models.Exam{Title: exam.Title})

	// 9. Course Lessons
	vidLesson := models.CourseLesson{
		ChapterID:            chapter1.ID,
		Title:                "الدرس الأول: ظاهرة إشعاع الجسم الأسود",
		Type:                 "video",
		OrderIndex:           1,
		IsFreePreview:        true,
		VideoDurationSeconds: 15 * 60,
	}
	facades.Orm().Query().FirstOrCreate(&vidLesson, models.CourseLesson{Title: vidLesson.Title})

	examLesson := models.CourseLesson{
		ChapterID:     chapter1.ID,
		Title:         "امتحان على الدرس الأول",
		Type:          "exam",
		ExamID:        &exam.ID,
		OrderIndex:    2,
		IsFreePreview: false,
	}
	facades.Orm().Query().FirstOrCreate(&examLesson, models.CourseLesson{Title: examLesson.Title})

	// 10. Exam Questions
	q1Opts, _ := json.Marshal([]map[string]any{
		{"id": "a", "text": "ماكس بلانك", "is_correct": true},
		{"id": "b", "text": "أينشتاين", "is_correct": false},
		{"id": "c", "text": "نيوتن", "is_correct": false},
	})
	q1 := models.ExamQuestion{
		ExamID:       exam.ID,
		Type:         "mcq",
		QuestionText: "من هو واضع نظرية الكم؟",
		OptionsJSON:  string(q1Opts),
		Points:       5,
		Explanation:  "بلانك هو من افترض أن الطاقة مكممة.",
	}
	facades.Orm().Query().FirstOrCreate(&q1, models.ExamQuestion{QuestionText: q1.QuestionText})

	q2 := models.ExamQuestion{
		ExamID:        exam.ID,
		Type:          "true_false",
		QuestionText:  "طاقة الفوتون تتناسب عكسياً مع تردده.",
		CorrectAnswer: "false",
		Points:        5,
		Explanation:   "تناسب طردي E=hv",
	}
	facades.Orm().Query().FirstOrCreate(&q2, models.ExamQuestion{QuestionText: q2.QuestionText})

	// 11. Course Enrollment
	enrollment := models.CourseEnrollment{
		StudentID:     student1.ID,
		CourseID:      course.ID,
		AmountPaid:    400.0,
		PaymentMethod: "wallet",
		Status:        "active",
		EnrolledAt:    time.Now(),
	}
	facades.Orm().Query().FirstOrCreate(&enrollment, models.CourseEnrollment{StudentID: student1.ID, CourseID: course.ID})

	// 12. Course Schedule
	schedule := models.CourseSchedule{
		TenantID:           tenant.ID,
		EducationalStageID: targetStage.ID,
		CourseID:           course.ID,
		DayOfWeek:          "Monday",
		StartTime:          "18:00",
		EndTime:            "20:00",
		Location:           "قاعة 1",
	}
	facades.Orm().Query().FirstOrCreate(&schedule, models.CourseSchedule{CourseID: course.ID, DayOfWeek: "Monday"})

	// 13. Video Mockup
	videoID := uuid.New().String()
	vid := models.Video{
		TenantID:     tenant.ID,
		VideoID:      videoID,
		OriginalName: "lesson1_quantum.mp4",
		Status:       "ready",
		Progress:     100,
		LessonID:     &vidLesson.ID,
		VideoURL:     "https://example.com/videos/" + videoID + "/index.m3u8",
	}
	facades.Orm().Query().FirstOrCreate(&vid, models.Video{OriginalName: "lesson1_quantum.mp4"})

	// 14. MongoDB Seeding: Tenant Auth Schema
	if database.MongoClient != nil {
		collection := database.MongoClient.Database("ofoq_mongo_db").Collection("tenant_auth_schemas")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		count, err := collection.CountDocuments(ctx, bson.M{"tenant_slug": "zewail-academy"})
		if err == nil && count == 0 {
			schema := models.TenantAuthSchema{
				ID:         primitive.NewObjectID(),
				TenantSlug: "zewail-academy",
				CustomFields: []models.CustomField{
					{FieldKey: "parent_phone", Label: "رقم ولي الأمر", Type: "text", IsRequired: true},
					{FieldKey: "school_name", Label: "اسم المدرسة", Type: "text", IsRequired: false},
				},
				RegistrationRules: map[string]any{
					"allow_guests": false,
					"require_otp":  true,
				},
			}
			_, err = collection.InsertOne(ctx, schema)
			if err != nil {
				log.Printf("Failed to seed MongoDB schema: %v", err)
			} else {
				log.Println("✅ Seeded MongoDB tenant_auth_schemas")
			}
		}

		// UI Layout Seeding for Next.js + Tailwind (Drag & Drop Editor)
		uiCollection := database.MongoClient.Database("ofoq_mongo_db").Collection("tenant_ui_layouts")
		uiCount, uiErr := uiCollection.CountDocuments(ctx, bson.M{"tenant_slug": "zewail-academy"})
		if uiErr == nil && uiCount == 0 {
			uiLayout := models.TenantUiLayout{
				ID:         primitive.NewObjectID(),
				TenantSlug: "zewail-academy",
				Theme: map[string]any{
					"colors": map[string]string{
						"primary":    "#2563eb", // blue-600
						"secondary":  "#475569", // slate-600
						"accent":     "#f59e0b", // amber-500
						"background": "#f8fafc", // slate-50
					},
					"fonts": map[string]string{
						"heading": "Cairo, sans-serif",
						"body":    "Tajawal, sans-serif",
					},
					"borderRadius": "0.75rem", // rounded-xl
				},
				Pages: []models.Page{
					{
						Name: "Home",
						Blocks: []models.Block{
							{
								Type:  "HeroSection",
								Order: 1,
								Props: map[string]any{
									"title":       "أهلاً بك في أكاديمية زويل",
									"subtitle":    "المنصة الأولى لتعلم الفيزياء والكيمياء الحديثة بأسلوب مبتكر",
									"buttonText":  "استكشف الكورسات",
									"buttonLink":  "/courses",
									"imageUrl":    "https://images.unsplash.com/photo-1516321318423-f06f85e504b3?q=80&w=1470&auto=format&fit=crop",
									"layout":      "split", // full, split, centered
									"tailwindcss": "bg-gradient-to-r from-blue-900 to-blue-700 text-white py-20 px-8 rounded-3xl mb-12 shadow-2xl",
								},
							},
							{
								Type:  "StatsRow",
								Order: 2,
								Props: map[string]any{
									"stats": []map[string]any{
										{"label": "طالب مسجل", "value": "+10,000"},
										{"label": "ساعة فيديو", "value": "+500"},
										{"label": "امتحان شامل", "value": "+200"},
									},
									"tailwindcss": "bg-white shadow-lg rounded-2xl p-8 grid grid-cols-1 md:grid-cols-3 gap-6 text-center mb-12 border border-slate-100",
								},
							},
							{
								Type:  "CourseGrid",
								Order: 3,
								Props: map[string]any{
									"title":       "أحدث الكورسات",
									"columns":     3,
									"limit":       6,
									"showPrice":   true,
									"tailwindcss": "container mx-auto py-12",
									"cardStyle":   "bg-white rounded-xl shadow-md overflow-hidden hover:shadow-xl transition-shadow duration-300 border border-slate-100",
								},
							},
							{
								Type:  "CallToAction",
								Order: 4,
								Props: map[string]any{
									"title":       "جاهز لتبدأ رحلتك؟",
									"description": "سجل الآن وانضم لآلاف الطلاب المتفوقين",
									"buttonText":  "اشتراك جديد",
									"tailwindcss": "bg-amber-500 text-white rounded-2xl p-12 text-center mt-12",
								},
							},
						},
					},
				},
			}
			_, err = uiCollection.InsertOne(ctx, uiLayout)
			if err != nil {
				log.Printf("Failed to seed MongoDB UI Layouts: %v", err)
			} else {
				log.Println("✅ Seeded MongoDB tenant_ui_layouts (Tailwind/Next.js ready)")
			}
		}

	} else {
		log.Println("⚠️ MongoDB client not initialized. Skipping Mongo seed.")
	}

	log.Println("✅ Dummy data seeding complete!")
	return nil
}
