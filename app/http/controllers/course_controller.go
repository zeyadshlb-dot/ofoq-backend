package controllers

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
	"goravel/app/services/realtime"
)

type CourseController struct{}

func NewCourseController() *CourseController {
	return &CourseController{}
}

// ─────────────────────────────────────────────────
// COURSES
// ─────────────────────────────────────────────────

// IndexCourses lists courses for a tenant/stage
func (r *CourseController) IndexCourses(ctx http.Context) http.Response {
	tID := ctx.Request().QueryInt("tenant_id")
	slug := ctx.Request().Query("slug")

	if tID == 0 && slug == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "tenant_id or slug is required"})
	}

	if tID == 0 && slug != "" {
		var tenant models.Tenant
		if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err != nil || tenant.ID == 0 {
			return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
		}
		tID = int(tenant.ID)
	}

	stageID := ctx.Request().QueryInt("educational_stage_id")
	appURL := facades.Config().GetString("app.url")

	query := facades.Orm().Query().Where("tenant_id = ?", tID)
	if stageID > 0 {
		query = query.Where("educational_stage_id = ?", stageID)
	}

	status := ctx.Request().Query("status", "active")
	if status != "all" {
		query = query.Where("status = ?", status)
	}

	var courses []models.Course
	// Apply TenantScope
	query.Scopes(scopes.TenantScope(ctx)).Order("order_index asc").Find(&courses)

	var result []map[string]any
	for _, c := range courses {
		item := map[string]any{
			"id":                   c.ID,
			"tenant_id":            c.TenantID,
			"educational_stage_id": c.EducationalStageID,
			"title":                c.Title,
			"description":          c.Description,
			"image_path":           c.ImagePath,
			"full_image_url":       "",
			"external_link":        c.ExternalLink,
			"pricing_type":         c.PricingType,
			"price":                c.Price,
			"discount_price":       c.DiscountPrice,
			"order_index":          c.OrderIndex,
			"status":               c.Status,
			"created_at":           c.CreatedAt,
		}
		if c.ImagePath != "" {
			item["full_image_url"] = fmt.Sprintf("%s/public/storage/%s", appURL, c.ImagePath)
		}

		// Count chapters and lessons
		chapterCount, _ := facades.Orm().Query().Model(&models.CourseChapter{}).Where("course_id = ?", c.ID).Count()
		item["chapters_count"] = chapterCount

		result = append(result, item)
	}

	return ctx.Response().Json(http.StatusOK, result)
}

// ShowCourse returns a full course with chapters and lessons
func (r *CourseController) ShowCourse(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	appURL := facades.Config().GetString("app.url")

	var course models.Course
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", id).First(&course); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Course not found"})
	}

	// Get chapters with their lessons
	var chapters []models.CourseChapter
	facades.Orm().Query().Where("course_id = ?", course.ID).Order("order_index asc").Find(&chapters)

	var chaptersResult []map[string]any
	for _, ch := range chapters {
		var lessons []models.CourseLesson
		facades.Orm().Query().Where("chapter_id = ?", ch.ID).Order("order_index asc").Find(&lessons)

		var lessonsResult []map[string]any
		for _, l := range lessons {
			lessonItem := map[string]any{
				"id":                     l.ID,
				"chapter_id":             l.ChapterID,
				"title":                  l.Title,
				"type":                   l.Type,
				"video_url":              l.VideoURL,
				"video_duration_seconds": l.VideoDurationSeconds,
				"pdf_path":               l.PdfPath,
				"full_pdf_url":           "",
				"exam_id":                l.ExamID,
				"order_index":            l.OrderIndex,
				"is_free_preview":        l.IsFreePreview,
				"status":                 l.Status,
				"live_session_id":        l.LiveSessionID,
				"created_at":             l.CreatedAt,
			}
			if l.PdfPath != "" {
				lessonItem["full_pdf_url"] = fmt.Sprintf("%s/public/storage/%s", appURL, l.PdfPath)
			}
			lessonsResult = append(lessonsResult, lessonItem)
		}

		chaptersResult = append(chaptersResult, map[string]any{
			"id":           ch.ID,
			"course_id":    ch.CourseID,
			"title":        ch.Title,
			"description":  ch.Description,
			"order_index":  ch.OrderIndex,
			"status":       ch.Status,
			"lessons":      lessonsResult,
			"lesson_count": len(lessonsResult),
			"created_at":   ch.CreatedAt,
		})
	}

	fullImageURL := ""
	if course.ImagePath != "" {
		fullImageURL = fmt.Sprintf("%s/public/storage/%s", appURL, course.ImagePath)
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"id":                   course.ID,
		"tenant_id":            course.TenantID,
		"educational_stage_id": course.EducationalStageID,
		"title":                course.Title,
		"description":          course.Description,
		"image_path":           course.ImagePath,
		"full_image_url":       fullImageURL,
		"external_link":        course.ExternalLink,
		"pricing_type":         course.PricingType,
		"price":                course.Price,
		"discount_price":       course.DiscountPrice,
		"order_index":          course.OrderIndex,
		"status":               course.Status,
		"chapters":             chaptersResult,
		"chapters_count":       len(chaptersResult),
		"created_at":           course.CreatedAt,
	})
}

// StoreCourse creates a new course
func (r *CourseController) StoreCourse(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	title := ctx.Request().Input("title")
	if title == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "title is required"})
	}

	tID := ctx.Request().InputInt("tenant_id")
	slug := ctx.Request().Input("slug")

	if tID == 0 && slug != "" {
		var tenant models.Tenant
		if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err == nil && tenant.ID != 0 {
			tID = int(tenant.ID)
		}
	}

	stageID := ctx.Request().InputInt("educational_stage_id")
	if tID == 0 || stageID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "tenant_id (or slug) and educational_stage_id are required"})
	}

	// Process image if uploaded
	imagePath := ""
	if _, _, err := ctx.Request().Origin().FormFile("image"); err == nil {
		processed, err := r.processImage(ctx)
		if err == nil {
			imagePath = processed
		}
	}

	course := models.Course{
		TenantID:           uint(tID),
		EducationalStageID: uint(stageID),
		Title:              title,
		Description:        ctx.Request().Input("description"),
		ImagePath:          imagePath,
		ExternalLink:       ctx.Request().Input("external_link"),
		PricingType:        ctx.Request().Input("pricing_type", "free"),
		Price:              float64(ctx.Request().InputInt("price", 0)),
		DiscountPrice:      float64(ctx.Request().InputInt("discount_price", 0)),
		OrderIndex:         ctx.Request().InputInt("order_index", 0),
		Status:             ctx.Request().Input("status", "active"),
	}

	if err := facades.Orm().Query().Create(&course); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	appURL := facades.Config().GetString("app.url")
	fullImageURL := ""
	if course.ImagePath != "" {
		fullImageURL = fmt.Sprintf("%s/public/storage/%s", appURL, course.ImagePath)
	}

	return ctx.Response().Json(http.StatusCreated, map[string]any{
		"id":                   course.ID,
		"tenant_id":            course.TenantID,
		"educational_stage_id": course.EducationalStageID,
		"title":                course.Title,
		"description":          course.Description,
		"image_path":           course.ImagePath,
		"full_image_url":       fullImageURL,
		"external_link":        course.ExternalLink,
		"pricing_type":         course.PricingType,
		"price":                course.Price,
		"discount_price":       course.DiscountPrice,
		"order_index":          course.OrderIndex,
		"status":               course.Status,
		"created_at":           course.CreatedAt,
	})
}

// UpdateCourse updates a course
func (r *CourseController) UpdateCourse(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	id := ctx.Request().RouteInt("id")
	var course models.Course
	// Ensure the instructor updating the course actually belongs to the active tenant scoped context
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", id).First(&course); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Course not found"})
	}

	if v := ctx.Request().Input("title"); v != "" {
		course.Title = v
	}
	if v := ctx.Request().Input("description"); v != "" {
		course.Description = v
	}
	if v := ctx.Request().Input("external_link"); v != "" {
		course.ExternalLink = v
	}
	if v := ctx.Request().Input("pricing_type"); v != "" {
		course.PricingType = v
	}
	if ctx.Request().Input("price") != "" {
		course.Price = float64(ctx.Request().InputInt("price"))
	}
	if ctx.Request().Input("discount_price") != "" {
		course.DiscountPrice = float64(ctx.Request().InputInt("discount_price"))
	}
	if ctx.Request().Input("order_index") != "" {
		course.OrderIndex = ctx.Request().InputInt("order_index")
	}
	if v := ctx.Request().Input("status"); v != "" {
		course.Status = v
	}
	if ctx.Request().Input("educational_stage_id") != "" {
		course.EducationalStageID = uint(ctx.Request().InputInt("educational_stage_id"))
	}

	// Optional new image
	if _, _, err := ctx.Request().Origin().FormFile("image"); err == nil {
		processed, err := r.processImage(ctx)
		if err == nil {
			course.ImagePath = processed
		}
	}

	facades.Orm().Query().Save(&course)
	appURL := facades.Config().GetString("app.url")
	fullImageURL := ""
	if course.ImagePath != "" {
		fullImageURL = fmt.Sprintf("%s/public/storage/%s", appURL, course.ImagePath)
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"id":                   course.ID,
		"tenant_id":            course.TenantID,
		"educational_stage_id": course.EducationalStageID,
		"title":                course.Title,
		"description":          course.Description,
		"image_path":           course.ImagePath,
		"full_image_url":       fullImageURL,
		"external_link":        course.ExternalLink,
		"pricing_type":         course.PricingType,
		"price":                course.Price,
		"discount_price":       course.DiscountPrice,
		"order_index":          course.OrderIndex,
		"status":               course.Status,
	})
}

// DestroyCourse deletes a course
func (r *CourseController) DestroyCourse(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	var course models.Course
	facades.Orm().Query().Where("id = ?", id).Delete(&course)
	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Course deleted"})
}

// EnrollStudent enrolls a student in a course
func (r *CourseController) EnrollStudent(ctx http.Context) http.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Student only"})
	}

	courseID := ctx.Request().InputInt("course_id")
	if courseID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "course_id is required"})
	}

	var course models.Course
	if err := facades.Orm().Query().Where("id = ?", courseID).First(&course); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Course not found"})
	}

	// Check if already enrolled
	existingCount, _ := facades.Orm().Query().Model(&models.CourseEnrollment{}).
		Where("course_id = ? AND student_id = ? AND status = ?", courseID, student.ID, "active").
		Count()

	if existingCount > 0 {
		return ctx.Response().Json(http.StatusConflict, map[string]any{"error": "Already enrolled in this course"})
	}

	// Calculate price
	actualPrice := course.Price
	if course.DiscountPrice > 0 && course.DiscountPrice < course.Price {
		actualPrice = course.DiscountPrice
	}

	// Check if paid course
	paymentMethod := "free"
	if course.PricingType == "paid" && actualPrice > 0 {
		// Check student balance
		if student.Balance < actualPrice {
			return ctx.Response().Json(http.StatusPaymentRequired, map[string]any{
				"error":    "Insufficient balance",
				"required": actualPrice,
				"balance":  student.Balance,
			})
		}

		// Deduct balance
		student.Balance -= actualPrice
		paymentMethod = "wallet"

		// Record transaction
		transaction := models.Transaction{
			TenantID: course.TenantID,
			Amount:   -actualPrice,
			Type:     "course_purchase",
		}
		facades.Orm().Query().Create(&transaction)
	}

	// Update student enrolled courses
	student.EnrolledCourseIDs = append(student.EnrolledCourseIDs, uint(courseID))
	
	// Explicitly update balance and enrolled_course_ids to ensure they are saved
	facades.Orm().Query().Model(&models.Student{}).Where("id = ?", student.ID).Update("balance", student.Balance)
	facades.Orm().Query().Model(&models.Student{}).Where("id = ?", student.ID).Update("enrolled_course_ids", student.EnrolledCourseIDs)

	enrollment := models.CourseEnrollment{
		CourseID:      uint(courseID),
		StudentID:     student.ID,
		AmountPaid:    actualPrice,
		PaymentMethod: paymentMethod,
		Status:        "active",
		EnrolledAt:    time.Now(),
	}

	if err := facades.Orm().Query().Create(&enrollment); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	// Send Real-time Dashboard Event
	go func() {
		event := realtime.DashboardEvent{
			Type:    "student_enrolled",
			Message: fmt.Sprintf("Student '%s' enrolled in course '%s'", student.Name, course.Title),
			Data: map[string]interface{}{
				"student_id": student.ID,
				"course_id":  course.ID,
				"amount":     actualPrice,
			},
			Timestamp: time.Now(),
		}
		realtime.Hub.Broadcast(event)
	}()

	return ctx.Response().Json(http.StatusCreated, map[string]any{
		"message":    "Enrolled successfully",
		"enrollment": enrollment,
	})
}

// ─────────────────────────────────────────────────
// CHAPTERS
// ─────────────────────────────────────────────────

// StoreChapter creates a new chapter for a course
func (r *CourseController) StoreChapter(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	courseID := ctx.Request().InputInt("course_id")
	title := ctx.Request().Input("title")
	if courseID == 0 || title == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "course_id and title are required"})
	}

	chapter := models.CourseChapter{
		CourseID:    uint(courseID),
		Title:       title,
		Description: ctx.Request().Input("description"),
		OrderIndex:  ctx.Request().InputInt("order_index", 0),
		Status:      ctx.Request().Input("status", "active"),
	}

	if err := facades.Orm().Query().Create(&chapter); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	return ctx.Response().Json(http.StatusCreated, chapter)
}

// UpdateChapter updates a chapter
func (r *CourseController) UpdateChapter(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	var chapter models.CourseChapter
	if err := facades.Orm().Query().Where("id = ?", id).First(&chapter); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Chapter not found"})
	}

	if v := ctx.Request().Input("title"); v != "" {
		chapter.Title = v
	}
	if v := ctx.Request().Input("description"); v != "" {
		chapter.Description = v
	}
	if ctx.Request().Input("order_index") != "" {
		chapter.OrderIndex = ctx.Request().InputInt("order_index")
	}
	if v := ctx.Request().Input("status"); v != "" {
		chapter.Status = v
	}

	facades.Orm().Query().Save(&chapter)
	return ctx.Response().Json(http.StatusOK, chapter)
}

// DestroyChapter deletes a chapter
func (r *CourseController) DestroyChapter(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	var chapter models.CourseChapter
	facades.Orm().Query().Where("id = ?", id).Delete(&chapter)
	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Chapter deleted"})
}

// ReorderChapters reorders chapters for a course
func (r *CourseController) ReorderChapters(ctx http.Context) http.Response {
	type OrderItem struct {
		ID         uint `json:"id"`
		OrderIndex int  `json:"order_index"`
	}

	var items []OrderItem
	if err := ctx.Request().Bind(&items); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Invalid body"})
	}

	for _, item := range items {
		facades.Orm().Query().Model(&models.CourseChapter{}).Where("id = ?", item.ID).Update("order_index", item.OrderIndex)
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Chapters reordered"})
}

// ─────────────────────────────────────────────────
// LESSONS
// ─────────────────────────────────────────────────

// StoreLesson creates a new lesson
func (r *CourseController) StoreLesson(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	chapterID := ctx.Request().InputInt("chapter_id")
	title := ctx.Request().Input("title")
	lessonType := ctx.Request().Input("type")
	if chapterID == 0 || title == "" || lessonType == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "chapter_id, title, and type are required"})
	}

	validTypes := map[string]bool{"video": true, "pdf": true, "exam": true, "live_session": true}
	if !validTypes[lessonType] {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "type must be: video, pdf, exam, or live_session"})
	}

	lesson := models.CourseLesson{
		ChapterID:     uint(chapterID),
		Title:         title,
		Type:          lessonType,
		OrderIndex:    ctx.Request().InputInt("order_index", 0),
		IsFreePreview: ctx.Request().InputBool("is_free_preview", false),
		Status:        ctx.Request().Input("status", "active"),
	}

	switch lessonType {
	case "video":
		lesson.VideoURL = ctx.Request().Input("video_url")
		lesson.VideoDurationSeconds = ctx.Request().InputInt("video_duration_seconds", 0)
	case "pdf":
		// Handle PDF upload
		pdfPath, err := r.processPDF(ctx)
		if err != nil {
			return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "PDF upload failed: " + err.Error()})
		}
		lesson.PdfPath = pdfPath
	case "exam":
		examID := ctx.Request().InputInt("exam_id")
		if examID == 0 {
			return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "exam_id is required for exam type"})
		}
		eid := uint(examID)
		lesson.ExamID = &eid
	}

	if err := facades.Orm().Query().Create(&lesson); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	appURL := facades.Config().GetString("app.url")
	result := map[string]any{
		"id":                     lesson.ID,
		"chapter_id":             lesson.ChapterID,
		"title":                  lesson.Title,
		"type":                   lesson.Type,
		"video_url":              lesson.VideoURL,
		"video_duration_seconds": lesson.VideoDurationSeconds,
		"pdf_path":               lesson.PdfPath,
		"full_pdf_url":           "",
		"exam_id":                lesson.ExamID,
		"order_index":            lesson.OrderIndex,
		"is_free_preview":        lesson.IsFreePreview,
		"status":                 lesson.Status,
		"created_at":             lesson.CreatedAt,
	}
	if lesson.PdfPath != "" {
		result["full_pdf_url"] = fmt.Sprintf("%s/public/storage/%s", appURL, lesson.PdfPath)
	}

	return ctx.Response().Json(http.StatusCreated, result)
}

// UpdateLesson updates a lesson
func (r *CourseController) UpdateLesson(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	var lesson models.CourseLesson
	if err := facades.Orm().Query().Where("id = ?", id).First(&lesson); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Lesson not found"})
	}

	if v := ctx.Request().Input("title"); v != "" {
		lesson.Title = v
	}
	if v := ctx.Request().Input("video_url"); v != "" {
		lesson.VideoURL = v
	}
	if ctx.Request().Input("video_duration_seconds") != "" {
		lesson.VideoDurationSeconds = ctx.Request().InputInt("video_duration_seconds")
	}
	if ctx.Request().Input("order_index") != "" {
		lesson.OrderIndex = ctx.Request().InputInt("order_index")
	}
	if v := ctx.Request().Input("status"); v != "" {
		lesson.Status = v
	}
	if ctx.Request().Input("is_free_preview") != "" {
		lesson.IsFreePreview = ctx.Request().InputBool("is_free_preview")
	}

	// Optional new PDF
	if _, _, err := ctx.Request().Origin().FormFile("pdf"); err == nil {
		pdfPath, err := r.processPDF(ctx)
		if err == nil {
			lesson.PdfPath = pdfPath
		}
	}

	facades.Orm().Query().Save(&lesson)
	return ctx.Response().Json(http.StatusOK, lesson)
}

// DestroyLesson deletes a lesson
func (r *CourseController) DestroyLesson(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	var lesson models.CourseLesson
	facades.Orm().Query().Where("id = ?", id).Delete(&lesson)
	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Lesson deleted"})
}

// ReorderLessons reorders lessons within a chapter
func (r *CourseController) ReorderLessons(ctx http.Context) http.Response {
	type OrderItem struct {
		ID         uint `json:"id"`
		OrderIndex int  `json:"order_index"`
	}

	var items []OrderItem
	if err := ctx.Request().Bind(&items); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Invalid body"})
	}

	for _, item := range items {
		facades.Orm().Query().Model(&models.CourseLesson{}).Where("id = ?", item.ID).Update("order_index", item.OrderIndex)
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Lessons reordered"})
}

// TrackProgress updates lesson progress for a student
func (r *CourseController) TrackProgress(ctx http.Context) http.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Student only"})
	}

	lessonID := ctx.Request().InputInt("lesson_id")
	if lessonID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "lesson_id is required"})
	}

	// Find or create progress
	var progress models.LessonProgress
	err := facades.Orm().Query().
		Where("student_id = ? AND lesson_id = ?", student.ID, lessonID).
		First(&progress)

	if err != nil {
		// Create new progress with correct IDs
		progress = models.LessonProgress{
			StudentID: student.ID,
			LessonID:  uint(lessonID),
		}
	} else {
		// Just in case, ensure the IDs are populated correctly
		progress.StudentID = student.ID
		progress.LessonID = uint(lessonID)
	}

	if ctx.Request().Input("progress_seconds") != "" {
		progress.ProgressSeconds = ctx.Request().InputInt("progress_seconds")
	}
	if ctx.Request().InputBool("is_completed") {
		progress.IsCompleted = true
		now := time.Now()
		progress.CompletedAt = &now
	}

	if progress.ID == 0 {
		if progress.IsCompleted {
			student.Points += 10
			facades.Orm().Query().Model(&models.Student{}).Where("id = ?", student.ID).Update("points", student.Points)
		}
		facades.Orm().Query().Create(&progress)
	} else {
		// If it's being marked completed now but wasn't before
		wasCompleted := false
		facades.Orm().Query().Model(&models.LessonProgress{}).Where("id = ?", progress.ID).Select("is_completed").Scan(&wasCompleted)

		facades.Orm().Query().Model(&models.LessonProgress{}).Where("id = ?", progress.ID).Update("progress_seconds", progress.ProgressSeconds)
		if progress.IsCompleted {
			if !wasCompleted {
				student.Points += 10
				facades.Orm().Query().Model(&models.Student{}).Where("id = ?", student.ID).Update("points", student.Points)
			}
			facades.Orm().Query().Model(&models.LessonProgress{}).Where("id = ?", progress.ID).Update("is_completed", true)
			facades.Orm().Query().Model(&models.LessonProgress{}).Where("id = ?", progress.ID).Update("completed_at", progress.CompletedAt)
		}
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"progress": progress,
		"student_points": student.Points,
	})
}

// MyProgress gets the progress for the current student
// @Summary My Progress
// @Description Get lesson progress data for the currently authenticated student
// @Tags Student Progress
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} models.LessonProgress
// @Router /lessons/progress [get]
func (r *CourseController) MyProgress(ctx http.Context) http.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Student only"})
	}

	var progress []models.LessonProgress
	facades.Orm().Query().Where("student_id = ?", student.ID).Find(&progress)

	return ctx.Response().Json(http.StatusOK, progress)
}

// ─────────────────────────────────────────────────
// IMAGE / PDF PROCESSING
// ─────────────────────────────────────────────────

func (r *CourseController) processImage(ctx http.Context) (string, error) {
	file, _, err := ctx.Request().Origin().FormFile("image")
	if err != nil {
		return "", err
	}
	defer file.Close()

	img, err := imaging.Decode(file)
	if err != nil {
		return "", fmt.Errorf("could not decode image: %v", err)
	}

	if img.Bounds().Dx() > 800 {
		img = imaging.Resize(img, 800, 0, imaging.Lanczos)
	}

	fileName := fmt.Sprintf("course_%d.webp", time.Now().UnixNano())
	relDir := "courses"
	facades.Storage().MakeDirectory(relDir)
	relPath := filepath.Join(relDir, fileName)
	absPath := filepath.Join("public/storage", relPath)
	// Ensure directory exists
	os.MkdirAll(filepath.Dir(absPath), 0755)
	
	out, err := os.Create(absPath)
	if err != nil {
		return "", fmt.Errorf("could not create file: %v", err)
	}
	defer out.Close()

	err = webp.Encode(out, img, &webp.Options{Lossless: false, Quality: 80})
	if err != nil {
		return "", fmt.Errorf("could not encode webp: %v", err)
	}

	return relPath, nil
}

func (r *CourseController) processPDF(ctx http.Context) (string, error) {
	file, header, err := ctx.Request().Origin().FormFile("pdf")
	if err != nil {
		return "", err
	}
	defer file.Close()

	// Generate unique filename
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".pdf"
	}
	fileName := fmt.Sprintf("lesson_%d%s", time.Now().UnixNano(), ext)
	relDir := "lessons/pdfs"
	facades.Storage().MakeDirectory(relDir)
	relPath := filepath.Join(relDir, fileName)
	absPath := filepath.Join("public/storage", relPath)

	// Ensure directory exists
	os.MkdirAll(filepath.Dir(absPath), 0755)

	out, err := os.Create(absPath)
	if err != nil {
		return "", fmt.Errorf("could not create file: %v", err)
	}
	defer out.Close()

	// Copy file content
	buf := make([]byte, 1024*1024) // 1MB buffer
	for {
		n, readErr := file.Read(buf)
		if n > 0 {
			out.Write(buf[:n])
		}
		if readErr != nil {
			break
		}
	}

	return relPath, nil
}
