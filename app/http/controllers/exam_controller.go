package controllers

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
)

// parseIntFromAny extracts an int from any type (float64 from JSON, string, etc.)
func parseIntFromAny(v any) int {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case float64:
		return int(val)
	case float32:
		return int(val)
	case int:
		return val
	case int64:
		return int(val)
	case string:
		n, _ := strconv.Atoi(val)
		return n
	case json.Number:
		n, _ := val.Int64()
		return int(n)
	default:
		n, _ := strconv.Atoi(fmt.Sprintf("%v", v))
		return n
	}
}

// parseStringFromAny extracts a string from any type
func parseStringFromAny(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

type ExamController struct{}

func NewExamController() *ExamController {
	return &ExamController{}
}

// ─────────────────────────────────────────────────
// EXAM CRUD
// ─────────────────────────────────────────────────

// IndexExams lists exams for a tenant
func (r *ExamController) IndexExams(ctx http.Context) http.Response {
	tID := ctx.Request().QueryInt("tenant_id")
	slug := ctx.Request().Query("slug")

	if tID == 0 && slug == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "tenant_id or slug is required"})
	}

	if tID == 0 && slug != "" {
		var tenant models.Tenant
		if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err == nil && tenant.ID != 0 {
			tID = int(tenant.ID)
		} else {
			return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Tenant not found"})
		}
	}

	var exams []models.Exam
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("tenant_id = ?", tID).Order("created_at desc").Find(&exams)

	var result []map[string]any
	for _, e := range exams {
		qCount, _ := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Model(&models.ExamQuestion{}).Where("exam_id = ?", e.ID).Count()

		attemptCount, _ := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Model(&models.ExamAttempt{}).Where("exam_id = ?", e.ID).Count()

		result = append(result, map[string]any{
			"id":                      e.ID,
			"tenant_id":               e.TenantID,
			"title":                   e.Title,
			"description":             e.Description,
			"duration_minutes":        e.DurationMinutes,
			"max_attempts":            e.MaxAttempts,
			"passing_score":           e.PassingScore,
			"shuffle_questions":       e.ShuffleQuestions,
			"shuffle_options":         e.ShuffleOptions,
			"show_correct_answers":    e.ShowCorrectAnswers,
			"show_score_after_submit": e.ShowScoreAfterSubmit,
			"status":                  e.Status,
			"questions_count":         qCount,
			"attempts_count":          attemptCount,
			"created_at":              e.CreatedAt,
		})
	}

	return ctx.Response().Json(http.StatusOK, result)
}

// ShowExam returns exam details with questions
func (r *ExamController) ShowExam(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	appURL := facades.Config().GetString("app.url")

	var exam models.Exam
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", id).First(&exam); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Exam not found"})
	}

	var questions []models.ExamQuestion
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("exam_id = ?", exam.ID).Order("order_index asc").Find(&questions)

	var questionsResult []map[string]any
	for _, q := range questions {
		qItem := map[string]any{
			"id":             q.ID,
			"exam_id":        q.ExamID,
			"type":           q.Type,
			"question_text":  q.QuestionText,
			"question_image": q.QuestionImage,
			"full_image_url": "",
			"options_json":   q.OptionsJSON,
			"correct_answer": q.CorrectAnswer,
			"points":         q.Points,
			"explanation":    q.Explanation,
			"order_index":    q.OrderIndex,
		}

		// Parse options JSON for convenience
		if q.OptionsJSON != "" {
			var opts any
			if json.Unmarshal([]byte(q.OptionsJSON), &opts) == nil {
				qItem["options"] = opts
			}
		}

		if q.QuestionImage != "" {
			qItem["full_image_url"] = fmt.Sprintf("%s/storage/%s", appURL, q.QuestionImage)
		}

		questionsResult = append(questionsResult, qItem)
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"id":                      exam.ID,
		"tenant_id":               exam.TenantID,
		"title":                   exam.Title,
		"description":             exam.Description,
		"duration_minutes":        exam.DurationMinutes,
		"max_attempts":            exam.MaxAttempts,
		"passing_score":           exam.PassingScore,
		"shuffle_questions":       exam.ShuffleQuestions,
		"shuffle_options":         exam.ShuffleOptions,
		"show_correct_answers":    exam.ShowCorrectAnswers,
		"show_score_after_submit": exam.ShowScoreAfterSubmit,
		"status":                  exam.Status,
		"questions":               questionsResult,
		"questions_count":         len(questionsResult),
		"created_at":              exam.CreatedAt,
	})
}

// StoreExam creates a new exam
func (r *ExamController) StoreExam(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	title := ctx.Request().Input("title")
	tID := ctx.Request().InputInt("tenant_id")
	slug := ctx.Request().Input("slug")

	if tID == 0 && slug != "" {
		var tenant models.Tenant
		queryErr := facades.Orm().Query().Where("slug = ?", slug).First(&tenant)
		if queryErr != nil {
			return ctx.Response().Json(http.StatusBadRequest, map[string]any{
				"error": fmt.Sprintf("Tenant not found with slug '%s': %s", slug, queryErr.Error()),
			})
		}
		if tenant.ID == 0 {
			return ctx.Response().Json(http.StatusBadRequest, map[string]any{
				"error": fmt.Sprintf("No tenant found with slug: '%s'", slug),
			})
		}
		tID = int(tenant.ID)
	}

	if title == "" || tID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{
			"error": fmt.Sprintf("title and tenant_id (or slug) are required. Got: title='%s', tID=%d, slug='%s'", title, tID, slug),
		})
	}

	exam := models.Exam{
		TenantID:             uint(tID),
		Title:                title,
		Description:          ctx.Request().Input("description"),
		DurationMinutes:      ctx.Request().InputInt("duration_minutes", 0),
		MaxAttempts:          ctx.Request().InputInt("max_attempts", 0),
		PassingScore:         float64(ctx.Request().InputInt("passing_score", 60)),
		ShuffleQuestions:     ctx.Request().InputBool("shuffle_questions", false),
		ShuffleOptions:       ctx.Request().InputBool("shuffle_options", false),
		ShowCorrectAnswers:   ctx.Request().InputBool("show_correct_answers", true),
		ShowScoreAfterSubmit: ctx.Request().InputBool("show_score_after_submit", true),
		Status:               ctx.Request().Input("status", "active"),
	}

	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Create(&exam); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	return ctx.Response().Json(http.StatusCreated, exam)
}

// UpdateExam updates exam settings
func (r *ExamController) UpdateExam(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	var exam models.Exam
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", id).First(&exam); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Exam not found"})
	}

	if v := ctx.Request().Input("title"); v != "" {
		exam.Title = v
	}
	if v := ctx.Request().Input("description"); v != "" {
		exam.Description = v
	}
	if ctx.Request().Input("duration_minutes") != "" {
		exam.DurationMinutes = ctx.Request().InputInt("duration_minutes")
	}
	if ctx.Request().Input("max_attempts") != "" {
		exam.MaxAttempts = ctx.Request().InputInt("max_attempts")
	}
	if ctx.Request().Input("passing_score") != "" {
		exam.PassingScore = float64(ctx.Request().InputInt("passing_score"))
	}
	if ctx.Request().Input("shuffle_questions") != "" {
		exam.ShuffleQuestions = ctx.Request().InputBool("shuffle_questions")
	}
	if ctx.Request().Input("shuffle_options") != "" {
		exam.ShuffleOptions = ctx.Request().InputBool("shuffle_options")
	}
	if ctx.Request().Input("show_correct_answers") != "" {
		exam.ShowCorrectAnswers = ctx.Request().InputBool("show_correct_answers")
	}
	if ctx.Request().Input("show_score_after_submit") != "" {
		exam.ShowScoreAfterSubmit = ctx.Request().InputBool("show_score_after_submit")
	}
	if v := ctx.Request().Input("status"); v != "" {
		exam.Status = v
	}

	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Save(&exam)
	return ctx.Response().Json(http.StatusOK, exam)
}

// DestroyExam deletes an exam
func (r *ExamController) DestroyExam(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	var exam models.Exam
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", id).Delete(&exam)
	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Exam deleted"})
}

// ─────────────────────────────────────────────────
// QUESTIONS CRUD
// ─────────────────────────────────────────────────

// StoreQuestion adds a question to an exam
func (r *ExamController) StoreQuestion(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	examID := ctx.Request().InputInt("exam_id")
	questionType := ctx.Request().Input("type")
	questionText := ctx.Request().Input("question_text")

	if examID == 0 || questionType == "" || questionText == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "exam_id, type, and question_text are required"})
	}

	validTypes := map[string]bool{
		"mcq": true, "true_false": true, "short_answer": true,
		"ordering": true, "matching": true, "fill_blank": true,
	}
	if !validTypes[questionType] {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{
			"error": "type must be one of: mcq, true_false, short_answer, ordering, matching, fill_blank",
		})
	}

	question := models.ExamQuestion{
		ExamID:        uint(examID),
		Type:          questionType,
		QuestionText:  questionText,
		OptionsJSON:   ctx.Request().Input("options_json"),
		CorrectAnswer: ctx.Request().Input("correct_answer"),
		Points:        float64(ctx.Request().InputInt("points", 1)),
		Explanation:   ctx.Request().Input("explanation"),
		OrderIndex:    ctx.Request().InputInt("order_index", 0),
	}

	// Handle question image upload
	if _, _, err := ctx.Request().Origin().FormFile("question_image"); err == nil {
		imgPath, err := r.processQuestionImage(ctx)
		if err == nil {
			question.QuestionImage = imgPath
		}
	}

	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Create(&question); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	appURL := facades.Config().GetString("app.url")
	result := map[string]any{
		"id":             question.ID,
		"exam_id":        question.ExamID,
		"type":           question.Type,
		"question_text":  question.QuestionText,
		"question_image": question.QuestionImage,
		"full_image_url": "",
		"options_json":   question.OptionsJSON,
		"correct_answer": question.CorrectAnswer,
		"points":         question.Points,
		"explanation":    question.Explanation,
		"order_index":    question.OrderIndex,
	}

	if question.OptionsJSON != "" {
		var opts any
		if json.Unmarshal([]byte(question.OptionsJSON), &opts) == nil {
			result["options"] = opts
		}
	}
	if question.QuestionImage != "" {
		result["full_image_url"] = fmt.Sprintf("%s/storage/%s", appURL, question.QuestionImage)
	}

	return ctx.Response().Json(http.StatusCreated, result)
}

// UpdateQuestion updates a question
func (r *ExamController) UpdateQuestion(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	var question models.ExamQuestion
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", id).First(&question); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Question not found"})
	}

	if v := ctx.Request().Input("question_text"); v != "" {
		question.QuestionText = v
	}
	if v := ctx.Request().Input("type"); v != "" {
		question.Type = v
	}
	if v := ctx.Request().Input("options_json"); v != "" {
		question.OptionsJSON = v
	}
	if v := ctx.Request().Input("correct_answer"); v != "" {
		question.CorrectAnswer = v
	}
	if ctx.Request().Input("points") != "" {
		question.Points = float64(ctx.Request().InputInt("points"))
	}
	if v := ctx.Request().Input("explanation"); v != "" {
		question.Explanation = v
	}
	if ctx.Request().Input("order_index") != "" {
		question.OrderIndex = ctx.Request().InputInt("order_index")
	}

	// Optional new image
	if _, _, err := ctx.Request().Origin().FormFile("question_image"); err == nil {
		imgPath, err := r.processQuestionImage(ctx)
		if err == nil {
			question.QuestionImage = imgPath
		}
	}

	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Save(&question)
	return ctx.Response().Json(http.StatusOK, question)
}

// DestroyQuestion deletes a question
func (r *ExamController) DestroyQuestion(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	var question models.ExamQuestion
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", id).Delete(&question)
	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Question deleted"})
}

// BulkStoreQuestions adds multiple questions at once
func (r *ExamController) BulkStoreQuestions(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	type QuestionInput struct {
		ExamID        uint    `json:"exam_id"`
		Type          string  `json:"type"`
		QuestionText  string  `json:"question_text"`
		OptionsJSON   string  `json:"options_json"`
		CorrectAnswer string  `json:"correct_answer"`
		Points        float64 `json:"points"`
		Explanation   string  `json:"explanation"`
		OrderIndex    int     `json:"order_index"`
	}

	var inputs []QuestionInput
	if err := ctx.Request().Bind(&inputs); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Invalid JSON body"})
	}

	var created []models.ExamQuestion
	for _, input := range inputs {
		points := input.Points
		if points == 0 {
			points = 1
		}

		q := models.ExamQuestion{
			ExamID:        input.ExamID,
			Type:          input.Type,
			QuestionText:  input.QuestionText,
			OptionsJSON:   input.OptionsJSON,
			CorrectAnswer: input.CorrectAnswer,
			Points:        points,
			Explanation:   input.Explanation,
			OrderIndex:    input.OrderIndex,
		}

		if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Create(&q); err == nil {
			created = append(created, q)
		}
	}

	return ctx.Response().Json(http.StatusCreated, map[string]any{
		"message":   fmt.Sprintf("%d questions created", len(created)),
		"questions": created,
	})
}

// ReorderQuestions updates the order_index of multiple questions
func (r *ExamController) ReorderQuestions(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	type ReorderItem struct {
		ID         uint `json:"id"`
		OrderIndex int  `json:"order_index"`
	}
	var items []ReorderItem
	if err := ctx.Request().Bind(&items); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "Invalid JSON body"})
	}

	for _, item := range items {
		facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Model(&models.ExamQuestion{}).Where("id = ?", item.ID).Update("order_index", item.OrderIndex)
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Questions reordered"})
}

// ─────────────────────────────────────────────────
// STUDENT EXAM TAKING FLOW
// ─────────────────────────────────────────────────

// StartExam begins an exam attempt for a student
func (r *ExamController) StartExam(ctx http.Context) http.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Student only"})
	}

	examID := ctx.Request().InputInt("exam_id")
	if examID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "exam_id is required"})
	}

	var exam models.Exam
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", examID).First(&exam); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Exam not found"})
	}

	// Check max attempts
	if exam.MaxAttempts > 0 {
		attemptCount, _ := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Model(&models.ExamAttempt{}).
			Where("exam_id = ? AND student_id = ?", examID, student.ID).
			Count()

		if int(attemptCount) >= exam.MaxAttempts {
			return ctx.Response().Json(http.StatusForbidden, map[string]any{
				"error":        "Maximum attempts reached",
				"max_attempts": exam.MaxAttempts,
				"used":         attemptCount,
			})
		}
	}

	// Check for in-progress attempts
	var inProgress models.ExamAttempt
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).
		Where("exam_id = ? AND student_id = ? AND status = ?", examID, student.ID, "in_progress").
		First(&inProgress)

	if inProgress.ID != 0 {
		// Resume existing attempt
		return r.getExamQuestionsForStudent(ctx, exam, inProgress)
	}

	// Calculate total points
	var totalPoints float64
	var questions []models.ExamQuestion
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("exam_id = ?", examID).Find(&questions)
	for _, q := range questions {
		totalPoints += q.Points
	}

	// Create new attempt
	attempt := models.ExamAttempt{
		ExamID:      uint(examID),
		StudentID:   student.ID,
		TotalPoints: totalPoints,
		Status:      "in_progress",
		StartedAt:   time.Now(),
	}

	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Create(&attempt); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	return r.getExamQuestionsForStudent(ctx, exam, attempt)
}

// getExamQuestionsForStudent returns questions without answers for student
func (r *ExamController) getExamQuestionsForStudent(ctx http.Context, exam models.Exam, attempt models.ExamAttempt) http.Response {
	appURL := facades.Config().GetString("app.url")

	var questions []models.ExamQuestion
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("exam_id = ?", exam.ID).Order("order_index asc").Find(&questions)

	// Shuffle if needed
	if exam.ShuffleQuestions {
		rng := rand.New(rand.NewSource(time.Now().UnixNano()))
		rng.Shuffle(len(questions), func(i, j int) {
			questions[i], questions[j] = questions[j], questions[i]
		})
	}

	var questionsResult []map[string]any
	for _, q := range questions {
		qItem := map[string]any{
			"id":             q.ID,
			"type":           q.Type,
			"question_text":  q.QuestionText,
			"question_image": q.QuestionImage,
			"full_image_url": "",
			"points":         q.Points,
			"order_index":    q.OrderIndex,
		}

		if q.QuestionImage != "" {
			qItem["full_image_url"] = fmt.Sprintf("%s/storage/%s", appURL, q.QuestionImage)
		}

		// Parse options and optionally shuffle
		if q.OptionsJSON != "" {
			var opts any
			if json.Unmarshal([]byte(q.OptionsJSON), &opts) == nil {
				// Shuffle options for MCQ if enabled
				if exam.ShuffleOptions && (q.Type == "mcq" || q.Type == "true_false") {
					if optSlice, ok := opts.([]any); ok {
						rng := rand.New(rand.NewSource(time.Now().UnixNano()))
						rng.Shuffle(len(optSlice), func(i, j int) {
							optSlice[i], optSlice[j] = optSlice[j], optSlice[i]
						})
						opts = optSlice
					}
				}
				qItem["options"] = opts
			}
		}

		// Don't send correct answers to student!
		// No correct_answer, no explanation

		// Check if student already answered this question in this attempt
		var existingAnswer models.ExamAnswer
		if facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).
			Where("attempt_id = ? AND question_id = ?", attempt.ID, q.ID).
			First(&existingAnswer) == nil {
			qItem["student_answer"] = map[string]any{
				"answer_text": existingAnswer.AnswerText,
				"answer_json": existingAnswer.AnswerJSON,
			}
		}

		questionsResult = append(questionsResult, qItem)
	}

	// Calculate remaining time
	var remainingSeconds int
	if exam.DurationMinutes > 0 {
		elapsed := time.Since(attempt.StartedAt).Seconds()
		remaining := float64(exam.DurationMinutes*60) - elapsed
		if remaining < 0 {
			remaining = 0
		}
		remainingSeconds = int(remaining)
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"attempt_id":        attempt.ID,
		"exam_id":           exam.ID,
		"title":             exam.Title,
		"description":       exam.Description,
		"duration_minutes":  exam.DurationMinutes,
		"remaining_seconds": remainingSeconds,
		"total_points":      attempt.TotalPoints,
		"status":            attempt.Status,
		"started_at":        attempt.StartedAt,
		"questions":         questionsResult,
		"questions_count":   len(questionsResult),
	})
}

// MyAttempts retrieves the current student's exam attempts
func (r *ExamController) MyAttempts(ctx http.Context) http.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Student only"})
	}

	var attempts []models.ExamAttempt
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("student_id = ?", student.ID).Order("started_at desc").Find(&attempts)

	// Attach exam info
	var results []map[string]any
	for _, attempt := range attempts {
		var exam models.Exam
		facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", attempt.ExamID).First(&exam)

		results = append(results, map[string]any{
			"attempt": attempt,
			"exam": map[string]any{
				"title":           exam.Title,
				"passing_score":   exam.PassingScore,
				"max_attempts":    exam.MaxAttempts,
				"duration_minutes": exam.DurationMinutes,
			},
		})
	}

	return ctx.Response().Json(http.StatusOK, results)
}

// AnswerQuestion saves/updates a student's answer for a question
func (r *ExamController) AnswerQuestion(ctx http.Context) http.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Student only"})
	}

	// Try multiple methods to read attempt_id
	attemptID := ctx.Request().InputInt("attempt_id")
	questionID := ctx.Request().InputInt("question_id")
	answerText := ctx.Request().Input("answer_text")
	answerJSON := ctx.Request().Input("answer_json")

	// Fallback: read raw body if Goravel Input didn't work
	if attemptID == 0 {
		var body map[string]any
		rawBody, _ := io.ReadAll(ctx.Request().Origin().Body)
		if len(rawBody) > 0 {
			json.Unmarshal(rawBody, &body)
			attemptID = parseIntFromAny(body["attempt_id"])
			questionID = parseIntFromAny(body["question_id"])
			if answerText == "" {
				answerText = parseStringFromAny(body["answer_text"])
			}
			if answerJSON == "" {
				answerJSON = parseStringFromAny(body["answer_json"])
			}
		}
	}

	if attemptID == 0 || questionID == 0 {
		allData := ctx.Request().All()
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{
			"error":     "attempt_id and question_id are required",
			"debug_all": allData,
		})
	}

	// Verify attempt belongs to student and is in progress
	var attempt models.ExamAttempt
	if err := facades.Orm().Query().
		Where("id = ? AND student_id = ? AND status = ?", attemptID, student.ID, "in_progress").
		First(&attempt); err != nil {
		return ctx.Response().Json(http.StatusForbidden, map[string]any{"error": "Invalid or completed attempt"})
	}

	// Verify exam ownership via TenantID
	var exam models.Exam
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", attempt.ExamID).First(&exam); err != nil {
		return ctx.Response().Json(http.StatusForbidden, map[string]any{"error": "Exam access denied"})
	}
	if exam.DurationMinutes > 0 {
		elapsed := time.Since(attempt.StartedAt).Minutes()
		if elapsed > float64(exam.DurationMinutes) {
			return ctx.Response().Json(http.StatusForbidden, map[string]any{"error": "Time is up!"})
		}
	}

	// Find or create answer
	var answer models.ExamAnswer
	err := facades.Orm().Query().
		Where("attempt_id = ? AND question_id = ?", attemptID, questionID).
		First(&answer)

	if err != nil {
		answer = models.ExamAnswer{
			AttemptID:  uint(attemptID),
			QuestionID: uint(questionID),
		}
	}

	answer.AnswerText = answerText
	answer.AnswerJSON = answerJSON

	if answer.ID == 0 {
		facades.Orm().Query().Create(&answer)
	} else {
		facades.Orm().Query().Save(&answer)
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"message": "Answer saved",
		"answer":  answer,
	})
}

// SubmitExam submits an exam attempt and grades it
func (r *ExamController) SubmitExam(ctx http.Context) http.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Student only"})
	}

	// Try multiple methods to read attempt_id
	attemptID := ctx.Request().InputInt("attempt_id")

	// Fallback: read raw body if Goravel Input didn't work
	if attemptID == 0 {
		var body map[string]any
		rawBody, _ := io.ReadAll(ctx.Request().Origin().Body)
		if len(rawBody) > 0 {
			json.Unmarshal(rawBody, &body)
			attemptID = parseIntFromAny(body["attempt_id"])
		}
	}

	if attemptID == 0 {
		allData := ctx.Request().All()
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{
			"error":     "attempt_id is required",
			"debug_all": allData,
		})
	}

	var attempt models.ExamAttempt
	if err := facades.Orm().Query().
		Where("id = ? AND student_id = ? AND status = ?", attemptID, student.ID, "in_progress").
		First(&attempt); err != nil {
		return ctx.Response().Json(http.StatusForbidden, map[string]any{"error": "Invalid or already submitted attempt"})
	}

	// Verify exam ownership
	var exam models.Exam
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", attempt.ExamID).First(&exam); err != nil {
		return ctx.Response().Json(http.StatusForbidden, map[string]any{"error": "Exam access denied"})
	}

	// Grade the exam
	score := r.gradeAttempt(attempt, exam)

	// Update attempt
	now := time.Now()
	attempt.Score = score
	attempt.Percentage = 0
	if attempt.TotalPoints > 0 {
		attempt.Percentage = math.Round((score/attempt.TotalPoints)*10000) / 100
	}
	attempt.Passed = attempt.Percentage >= exam.PassingScore
	attempt.Status = "graded"
	attempt.SubmittedAt = &now
	facades.Orm().Query().Save(&attempt)

	// Award Gamification Points (Score rounded)
	pointsEarned := int(math.Round(score))
	if pointsEarned > 0 {
		student.Points += pointsEarned
		facades.Orm().Query().Model(&models.Student{}).Where("id = ?", student.ID).Update("points", student.Points)
	}

	// Build response
	result := map[string]any{
		"attempt_id":   attempt.ID,
		"exam_id":      attempt.ExamID,
		"status":       attempt.Status,
		"submitted_at": attempt.SubmittedAt,
	}

	if exam.ShowScoreAfterSubmit {
		result["score"] = attempt.Score
		result["total_points"] = attempt.TotalPoints
		result["percentage"] = attempt.Percentage
		result["passed"] = attempt.Passed
		result["passing_score"] = exam.PassingScore
	}

	// Include detailed answers if show_correct_answers is enabled
	if exam.ShowCorrectAnswers {
		var answers []models.ExamAnswer
		facades.Orm().Query().Where("attempt_id = ?", attempt.ID).Find(&answers)

		var detailedAnswers []map[string]any
		for _, ans := range answers {
			var question models.ExamQuestion
			facades.Orm().Query().Where("id = ?", ans.QuestionID).First(&question)

			item := map[string]any{
				"id":               ans.QuestionID,
				"question_id":      ans.QuestionID,
				"question_text":    question.QuestionText,
				"type":             question.Type,
				"question_type":    question.Type,
				"your_answer":      ans.AnswerText,
				"your_answer_json": ans.AnswerJSON,
				"correct_answer":   question.CorrectAnswer,
				"is_correct":       ans.IsCorrect,
				"points_earned":    ans.PointsEarned,
				"max_points":       question.Points,
				"explanation":      question.Explanation,
			}

			if question.OptionsJSON != "" {
				var opts any
				if json.Unmarshal([]byte(question.OptionsJSON), &opts) == nil {
					item["options"] = opts
				}
			}

			detailedAnswers = append(detailedAnswers, item)
		}
		result["answers"] = detailedAnswers
	}

	return ctx.Response().Json(http.StatusOK, result)
}

// gradeAttempt grades all answers in an attempt
func (r *ExamController) gradeAttempt(attempt models.ExamAttempt, exam models.Exam) float64 {
	var answers []models.ExamAnswer
	facades.Orm().Query().Where("attempt_id = ?", attempt.ID).Find(&answers)

	var totalScore float64

	for _, ans := range answers {
		var question models.ExamQuestion
		if err := facades.Orm().Query().Where("id = ?", ans.QuestionID).First(&question); err != nil {
			continue
		}

		earned := r.gradeQuestion(question, ans)
		ans.PointsEarned = earned
		ans.IsCorrect = earned >= question.Points
		facades.Orm().Query().Save(&ans)
		totalScore += earned
	}

	return totalScore
}

// gradeQuestion grades a single question
func (r *ExamController) gradeQuestion(q models.ExamQuestion, a models.ExamAnswer) float64 {
	switch q.Type {
	case "mcq":
		return r.gradeMCQ(q, a)
	case "true_false":
		return r.gradeTrueFalse(q, a)
	case "short_answer":
		return r.gradeShortAnswer(q, a)
	case "ordering":
		return r.gradeOrdering(q, a)
	case "matching":
		return r.gradeMatching(q, a)
	case "fill_blank":
		return r.gradeFillBlank(q, a)
	}
	return 0
}

// ─────────────────────────────────────────────────
// GRADING LOGIC PER QUESTION TYPE
// ─────────────────────────────────────────────────

// gradeMCQ grades multiple choice questions
// Options JSON format: [{"id":"a","text":"Option A","is_correct":true}, ...]
// Student answer_json: "a" or ["a","c"] for multi-select
func (r *ExamController) gradeMCQ(q models.ExamQuestion, a models.ExamAnswer) float64 {
	var options []map[string]any
	if err := json.Unmarshal([]byte(q.OptionsJSON), &options); err != nil {
		return 0
	}

	// Find correct option IDs
	correctIDs := make(map[string]bool)
	for _, opt := range options {
		// Robust is_correct check from JSON
		isCorrect := false
		if v, ok := opt["is_correct"]; ok {
			switch val := v.(type) {
			case bool:
				isCorrect = val
			case string:
				isCorrect = (strings.ToLower(val) == "true" || val == "1")
			case float64:
				isCorrect = (val == 1)
			}
		}

		if isCorrect {
			id := fmt.Sprintf("%v", opt["id"])
			correctIDs[id] = true
		}
	}

	// Parse student answer
	answerText := strings.TrimSpace(a.AnswerText)
	if answerText == "" && a.AnswerJSON != "" {
		answerText = a.AnswerJSON
	}

	// Try parsing as array first (multi-select)
	var selectedIDs []string
	if err := json.Unmarshal([]byte(answerText), &selectedIDs); err != nil {
		// Single answer
		selectedIDs = []string{strings.Trim(answerText, `"`)}
	}

	studentIDs := make(map[string]bool)
	for _, id := range selectedIDs {
		studentIDs[id] = true
	}

	// Check if answer is correct
	if len(correctIDs) == len(studentIDs) {
		allCorrect := true
		for id := range correctIDs {
			if !studentIDs[id] {
				allCorrect = false
				break
			}
		}
		if allCorrect {
			return q.Points
		}
	}

	// Partial scoring: give partial credit for multi-select
	if len(correctIDs) > 1 {
		correctCount := 0
		for id := range studentIDs {
			if correctIDs[id] {
				correctCount++
			}
		}
		if correctCount > 0 {
			return q.Points * float64(correctCount) / float64(len(correctIDs))
		}
	}

	return 0
}

// gradeTrueFalse grades true/false questions
// correct_answer: "true" or "false"
func (r *ExamController) gradeTrueFalse(q models.ExamQuestion, a models.ExamAnswer) float64 {
	studentAnswer := strings.TrimSpace(strings.ToLower(a.AnswerText))
	correctAnswer := strings.TrimSpace(strings.ToLower(q.CorrectAnswer))

	// If CorrectAnswer column is empty, try to find it in OptionsJSON
	if correctAnswer == "" && q.OptionsJSON != "" {
		var options []map[string]any
		if err := json.Unmarshal([]byte(q.OptionsJSON), &options); err == nil {
			for _, opt := range options {
				isCorrect := false
				if v, ok := opt["is_correct"]; ok {
					switch val := v.(type) {
					case bool:
						isCorrect = val
					case string:
						isCorrect = (strings.ToLower(val) == "true" || val == "1")
					case float64:
						isCorrect = (val == 1)
					}
				}
				if isCorrect {
					correctAnswer = strings.TrimSpace(strings.ToLower(fmt.Sprintf("%v", opt["id"])))
					break
				}
			}
		}
	}

	if studentAnswer != "" && studentAnswer == correctAnswer {
		return q.Points
	}
	return 0
}

// gradeShortAnswer grades short answer questions
// correct_answer: the expected answer (case-insensitive comparison)
func (r *ExamController) gradeShortAnswer(q models.ExamQuestion, a models.ExamAnswer) float64 {
	studentAnswer := strings.TrimSpace(strings.ToLower(a.AnswerText))
	correctAnswer := strings.TrimSpace(strings.ToLower(q.CorrectAnswer))

	// Support multiple correct answers separated by ||
	correctOptions := strings.Split(correctAnswer, "||")
	for _, opt := range correctOptions {
		if strings.TrimSpace(opt) == studentAnswer {
			return q.Points
		}
	}

	return 0
}

// gradeOrdering grades ordering questions
// Options JSON: [{"id":"1","text":"Step 1","correct_position":1}, ...]
// Student answer_json: ["3","1","2","4"] (ordered IDs)
func (r *ExamController) gradeOrdering(q models.ExamQuestion, a models.ExamAnswer) float64 {
	type OrderOption struct {
		ID              string `json:"id"`
		Text            string `json:"text"`
		CorrectPosition int    `json:"correct_position"`
	}

	var options []OrderOption
	if err := json.Unmarshal([]byte(q.OptionsJSON), &options); err != nil {
		return 0
	}

	answerText := a.AnswerJSON
	if answerText == "" {
		answerText = a.AnswerText
	}

	var studentOrder []string
	if err := json.Unmarshal([]byte(answerText), &studentOrder); err != nil {
		return 0
	}

	// Build correct order map
	correctOrder := make(map[string]int)
	for _, opt := range options {
		correctOrder[opt.ID] = opt.CorrectPosition
	}

	// Check how many are in the correct position
	correctCount := 0
	for i, id := range studentOrder {
		if correctOrder[id] == i+1 {
			correctCount++
		}
	}

	if correctCount == len(options) {
		return q.Points
	}

	// Partial credit
	return q.Points * float64(correctCount) / float64(len(options))
}

// gradeMatching grades matching questions
// Options JSON: [{"left":"Capital of Egypt","right":"Cairo"}, ...]
// Student answer_json: [{"left":"Capital of Egypt","right":"Cairo"}, ...]
func (r *ExamController) gradeMatching(q models.ExamQuestion, a models.ExamAnswer) float64 {
	type MatchPair struct {
		Left  string `json:"left"`
		Right string `json:"right"`
	}

	var correctPairs []MatchPair
	if err := json.Unmarshal([]byte(q.OptionsJSON), &correctPairs); err != nil {
		return 0
	}

	answerText := a.AnswerJSON
	if answerText == "" {
		answerText = a.AnswerText
	}

	var studentPairs []MatchPair
	if err := json.Unmarshal([]byte(answerText), &studentPairs); err != nil {
		return 0
	}

	// Build correct map
	correctMap := make(map[string]string)
	for _, p := range correctPairs {
		correctMap[strings.ToLower(strings.TrimSpace(p.Left))] = strings.ToLower(strings.TrimSpace(p.Right))
	}

	// Check student answers
	correctCount := 0
	for _, sp := range studentPairs {
		left := strings.ToLower(strings.TrimSpace(sp.Left))
		right := strings.ToLower(strings.TrimSpace(sp.Right))
		if correctMap[left] == right {
			correctCount++
		}
	}

	if correctCount == len(correctPairs) {
		return q.Points
	}

	// Partial credit
	return q.Points * float64(correctCount) / float64(len(correctPairs))
}

// gradeFillBlank grades fill-in-the-blank questions
// Question text contains {{blank}} placeholders
// correct_answer: "answer1||answer2" (for multiple blanks, separated by ||)
// Student answer_text: "answer1||answer2"
func (r *ExamController) gradeFillBlank(q models.ExamQuestion, a models.ExamAnswer) float64 {
	correctAnswers := strings.Split(q.CorrectAnswer, "||")
	studentAnswers := strings.Split(a.AnswerText, "||")

	if len(correctAnswers) == 0 {
		return 0
	}

	correctCount := 0
	for i, correct := range correctAnswers {
		if i < len(studentAnswers) {
			if strings.TrimSpace(strings.ToLower(correct)) == strings.TrimSpace(strings.ToLower(studentAnswers[i])) {
				correctCount++
			}
		}
	}

	if correctCount == len(correctAnswers) {
		return q.Points
	}

	// Partial credit
	return q.Points * float64(correctCount) / float64(len(correctAnswers))
}

// ─────────────────────────────────────────────────
// EXAM RESULTS & ANALYTICS
// ─────────────────────────────────────────────────

// GetExamResults returns all attempts for an exam (instructor view)
func (r *ExamController) GetExamResults(ctx http.Context) http.Response {
	examID := ctx.Request().RouteInt("id")

	var exam models.Exam
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", examID).First(&exam); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Exam not found"})
	}

	var attempts []models.ExamAttempt
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).
		Where("exam_id = ? AND status = ?", examID, "graded").
		Order("percentage desc").
		Find(&attempts)

	var results []map[string]any
	for _, a := range attempts {
		var student models.Student
		facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", a.StudentID).First(&student)

		results = append(results, map[string]any{
			"attempt_id":    a.ID,
			"student_id":    a.StudentID,
			"student_name":  student.Name,
			"student_phone": student.Phone,
			"score":         a.Score,
			"total_points":  a.TotalPoints,
			"percentage":    a.Percentage,
			"passed":        a.Passed,
			"started_at":    a.StartedAt,
			"submitted_at":  a.SubmittedAt,
		})
	}

	// Analytics
	totalAttempts, _ := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Model(&models.ExamAttempt{}).Where("exam_id = ? AND status = ?", examID, "graded").Count()
	passedCount, _ := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Model(&models.ExamAttempt{}).Where("exam_id = ? AND status = ? AND passed = ?", examID, "graded", true).Count()

	var avgScore float64
	if totalAttempts > 0 {
		var sumScore float64
		for _, a := range attempts {
			sumScore += a.Percentage
		}
		avgScore = math.Round(sumScore/float64(totalAttempts)*100) / 100
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"exam_id":        examID,
		"exam_title":     exam.Title,
		"total_attempts": totalAttempts,
		"passed_count":   passedCount,
		"failed_count":   totalAttempts - passedCount,
		"pass_rate":      0,
		"avg_score":      avgScore,
		"results":        results,
	})
}

// GetStudentAttemptDetails returns detailed results for a specific attempt
func (r *ExamController) GetStudentAttemptDetails(ctx http.Context) http.Response {
	attemptID := ctx.Request().RouteInt("id")

	var attempt models.ExamAttempt
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", attemptID).First(&attempt); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Attempt not found"})
	}

	var exam models.Exam
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", attempt.ExamID).First(&exam)

	var answers []models.ExamAnswer
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("attempt_id = ?", attempt.ID).Find(&answers)

	var detailedAnswers []map[string]any
	for _, ans := range answers {
		var question models.ExamQuestion
		facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", ans.QuestionID).First(&question)

		item := map[string]any{
			"id":                  ans.QuestionID,
			"question_id":         ans.QuestionID,
			"type":                question.Type,
			"question_type":       question.Type,
			"question_text":       question.QuestionText,
			"correct_answer":      question.CorrectAnswer,
			"student_answer":      ans.AnswerText,
			"student_answer_json": ans.AnswerJSON,
			"is_correct":          ans.IsCorrect,
			"points_earned":       ans.PointsEarned,
			"max_points":          question.Points,
			"explanation":         question.Explanation,
		}

		if question.OptionsJSON != "" {
			var opts any
			if json.Unmarshal([]byte(question.OptionsJSON), &opts) == nil {
				item["options"] = opts
			}
		}

		detailedAnswers = append(detailedAnswers, item)
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"attempt_id":   attempt.ID,
		"exam_id":      attempt.ExamID,
		"exam_title":   exam.Title,
		"score":        attempt.Score,
		"total_points": attempt.TotalPoints,
		"percentage":   attempt.Percentage,
		"passed":       attempt.Passed,
		"started_at":   attempt.StartedAt,
		"submitted_at": attempt.SubmittedAt,
		"answers":      detailedAnswers,
	})
}

// ─────────────────────────────────────────────────
// IMAGE PROCESSING
// ─────────────────────────────────────────────────

func (r *ExamController) processQuestionImage(ctx http.Context) (string, error) {
	file, _, err := ctx.Request().Origin().FormFile("question_image")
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

	fileName := fmt.Sprintf("question_%d.webp", time.Now().UnixNano())
	relDir := "exams/questions"
	facades.Storage().MakeDirectory(relDir)
	relPath := filepath.Join(relDir, fileName)
	absPath := filepath.Join("public/storage", relPath)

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
