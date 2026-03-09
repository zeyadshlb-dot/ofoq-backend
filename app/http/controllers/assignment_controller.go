package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	ghttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/utils"
)

type AssignmentController struct{}

func NewAssignmentController() *AssignmentController {
	return &AssignmentController{}
}

// ─── Instructor: Create Assignment ───
func (c *AssignmentController) Create(ctx ghttp.Context) ghttp.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, 401, "غير مصرح", nil)
	}

	var tenant models.Tenant
	facades.Orm().Query().Where("instructor_id = ?", instructor.ID).First(&tenant)
	if tenant.ID == 0 {
		return utils.Error(ctx, 404, "المنصة غير موجودة", nil)
	}

	title := ctx.Request().Input("title")
	description := ctx.Request().Input("description")
	courseID := ctx.Request().Input("course_id")
	dueDate := ctx.Request().Input("due_date")
	maxScoreStr := ctx.Request().Input("max_score", "100")
	maxScore, _ := strconv.ParseFloat(maxScoreStr, 64)
	if maxScore == 0 {
		maxScore = 100
	}

	if title == "" || courseID == "" {
		return utils.Error(ctx, 400, "العنوان والكورس مطلوبين", nil)
	}

	// Verify course ownership
	var course models.Course
	facades.Orm().Query().Where("id = ? AND tenant_id = ?", courseID, tenant.ID).First(&course)
	if course.ID == 0 {
		return utils.Error(ctx, 403, "غير مصرح لك بتعيين واجب لهذا الكورس", nil)
	}

	assignment := models.Assignment{
		TenantID:    tenant.ID,
		CourseID:    uint(ctx.Request().InputInt("course_id")),
		Title:       title,
		Description: description,
		DueDate:     dueDate,
		MaxScore:    maxScore,
		Status:      "active",
	}

	if err := facades.Orm().Query().Create(&assignment); err != nil {
		return utils.Error(ctx, 500, "فشل إنشاء الواجب", err.Error())
	}

	return utils.Success(ctx, assignment, "تم إنشاء الواجب بنجاح")
}

// ─── Instructor: List Assignments ───
func (c *AssignmentController) Index(ctx ghttp.Context) ghttp.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, 401, "غير مصرح", nil)
	}

	var tenant models.Tenant
	facades.Orm().Query().Where("instructor_id = ?", instructor.ID).First(&tenant)

	var assignments []models.Assignment
	facades.Orm().Query().Where("tenant_id = ?", tenant.ID).OrderByDesc("created_at").Get(&assignments)

	// Enrich with submission counts
	type AssignmentWithStats struct {
		models.Assignment
		TotalSubmissions int64 `json:"total_submissions"`
		GradedCount      int64 `json:"graded_count"`
		PendingCount     int64 `json:"pending_count"`
		CourseName       string `json:"course_name"`
	}

	var result []AssignmentWithStats
	for _, a := range assignments {
		total, _ := facades.Orm().Query().Table("assignment_submissions").Where("assignment_id = ?", a.ID).Count()
		graded, _ := facades.Orm().Query().Table("assignment_submissions").Where("assignment_id = ? AND status = ?", a.ID, "graded").Count()

		var course models.Course
		facades.Orm().Query().Where("id = ?", a.CourseID).First(&course)

		result = append(result, AssignmentWithStats{
			Assignment:       a,
			TotalSubmissions: total,
			GradedCount:      graded,
			PendingCount:     total - graded,
			CourseName:       course.Title,
		})
	}

	return utils.Success(ctx, result, "تم جلب الواجبات")
}

// ─── Instructor: Get Submissions for an Assignment ───
func (c *AssignmentController) GetSubmissions(ctx ghttp.Context) ghttp.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, 401, "غير مصرح", nil)
	}

	assignmentID := ctx.Request().Route("id")

	var submissions []models.AssignmentSubmission
	facades.Orm().Query().Where("assignment_id = ?", assignmentID).OrderByDesc("created_at").Get(&submissions)

	// Enrich with student names
	type SubmissionWithStudent struct {
		models.AssignmentSubmission
		StudentName  string `json:"student_name"`
		StudentPhone string `json:"student_phone"`
	}

	var result []SubmissionWithStudent
	for _, s := range submissions {
		var student models.Student
		facades.Orm().Query().Where("id = ?", s.StudentID).First(&student)
		result = append(result, SubmissionWithStudent{
			AssignmentSubmission: s,
			StudentName:         student.Name,
			StudentPhone:        student.Phone,
		})
	}

	return utils.Success(ctx, result, "تم جلب الإجابات")
}

// ─── Instructor: Grade a Submission ───
func (c *AssignmentController) Grade(ctx ghttp.Context) ghttp.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, 401, "غير مصرح", nil)
	}

	submissionID := ctx.Request().Route("id")
	scoreStr := ctx.Request().Input("score", "0")
	score, _ := strconv.ParseFloat(scoreStr, 64)
	feedback := ctx.Request().Input("feedback")

	var submission models.AssignmentSubmission
	if err := facades.Orm().Query().Where("id = ?", submissionID).First(&submission); err != nil || submission.ID == 0 {
		return utils.Error(ctx, 404, "الإجابة غير موجودة", nil)
	}

	submission.Score = score
	submission.Feedback = feedback
	submission.Status = "graded"

	if err := facades.Orm().Query().Save(&submission); err != nil {
		return utils.Error(ctx, 500, "فشل حفظ الدرجة", err.Error())
	}

	return utils.Success(ctx, submission, "تم تقييم الإجابة بنجاح")
}

// ─── Instructor: Generate AI Feedback ───
func (c *AssignmentController) GenerateAIFeedback(ctx ghttp.Context) ghttp.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, 401, "غير مصرح", nil)
	}

	submissionID := ctx.Request().Route("id")
	var submission models.AssignmentSubmission
	if err := facades.Orm().Query().Where("id = ?", submissionID).First(&submission); err != nil || submission.ID == 0 {
		return utils.Error(ctx, 404, "الإجابة غير موجودة", nil)
	}

	// Get assignment details
	var assignment models.Assignment
	facades.Orm().Query().Where("id = ?", submission.AssignmentID).First(&assignment)

	// Get student name
	var student models.Student
	facades.Orm().Query().Where("id = ?", submission.StudentID).First(&student)

	// Build AI prompt
	prompt := fmt.Sprintf(`أنت مصحح امتحانات ذكي. قم بتقييم إجابة الطالب على الواجب التالي:

📝 عنوان الواجب: %s
📋 وصف الواجب: %s
💯 الدرجة الكبرى: %.0f

👤 الطالب: %s
✍️ إجابة الطالب: %s

المطلوب:
1. قيّم الإجابة بشكل عادل ومهني
2. اقترح درجة من %.0f
3. اكتب ملاحظات تفصيلية للطالب (نقاط القوة والضعف)
4. اكتب الحل الكامل النموذجي للسؤال
5. اكتب نصائح للتحسين

أجب بالعربية بأسلوب مهذب ومحفز.`,
		assignment.Title, assignment.Description, assignment.MaxScore,
		student.Name, submission.AnswerText, assignment.MaxScore)

	// Call Groq API
	messages := []map[string]string{
		{"role": "system", "content": "أنت مصحح واجبات ذكي في منصة أفق التعليمية. تقييمك عادل ودقيق ومحفز."},
		{"role": "user", "content": prompt},
	}

	groqReq := map[string]any{
		"model":       "openai/gpt-oss-120b",
		"messages":    messages,
		"temperature": 0.7,
		"max_tokens":  4096,
	}

	jsonBody, _ := json.Marshal(groqReq)
	hReq, _ := http.NewRequest("POST", facades.Config().GetString("app.groq_api_url"), bytes.NewBuffer(jsonBody))
	hReq.Header.Set("Authorization", "Bearer "+facades.Config().GetString("app.groq_api_key"))
	hReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(hReq)
	if err != nil {
		return utils.Error(ctx, 500, "فشل الاتصال بالذكاء الاصطناعي", err.Error())
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var aiResp struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	json.Unmarshal(body, &aiResp)

	aiFeedback := ""
	if len(aiResp.Choices) > 0 {
		aiFeedback = aiResp.Choices[0].Message.Content
	}

	// Save AI feedback
	submission.AIFeedback = aiFeedback
	facades.Orm().Query().Save(&submission)

	return utils.Success(ctx, map[string]any{
		"ai_feedback":   aiFeedback,
		"submission_id": submission.ID,
	}, "تم إنشاء التقييم بالذكاء الاصطناعي")
}

// ─── Student: Get My Assignments ───
func (c *AssignmentController) StudentAssignments(ctx ghttp.Context) ghttp.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil || student.ID == 0 {
		return utils.Error(ctx, 401, "يرجى تسجيل الدخول", nil)
	}

	// Get courses the student is enrolled in
	var enrollments []struct {
		CourseID uint `json:"course_id"`
	}
	facades.Orm().Query().Table("tenant_course_enrollments").
		Where("student_id = ? AND status = ?", student.ID, "active").
		Select("course_id").Scan(&enrollments)

	var courseIDs []any
	for _, e := range enrollments {
		courseIDs = append(courseIDs, e.CourseID)
	}

	if len(courseIDs) == 0 {
		return utils.Success(ctx, []any{}, "لا توجد واجبات")
	}

	var assignments []models.Assignment
	facades.Orm().Query().Where("course_id IN ? AND status = ?", courseIDs, "active").OrderByDesc("created_at").Get(&assignments)

	// Enrich with course name and submission status
	type StudentAssignment struct {
		models.Assignment
		CourseName    string  `json:"course_name"`
		Submitted     bool    `json:"submitted"`
		MyScore       float64 `json:"my_score"`
		MyStatus      string  `json:"my_status"`
		Feedback      string  `json:"feedback"`
		AIFeedback    string  `json:"ai_feedback"`
		MyAnswerText  string  `json:"my_answer_text"`
		MyAnswerImage string  `json:"my_answer_image"`
		SubmissionID  uint    `json:"submission_id"`
	}

	var result []StudentAssignment
	for _, a := range assignments {
		var course models.Course
		facades.Orm().Query().Where("id = ?", a.CourseID).First(&course)

		sa := StudentAssignment{
			Assignment: a,
			CourseName: course.Title,
		}

		var sub models.AssignmentSubmission
		facades.Orm().Query().Where("assignment_id = ? AND student_id = ?", a.ID, student.ID).First(&sub)
		if sub.ID > 0 {
			sa.Submitted = true
			sa.MyScore = sub.Score
			sa.MyStatus = sub.Status
			sa.Feedback = sub.Feedback
			sa.AIFeedback = sub.AIFeedback
			sa.MyAnswerText = sub.AnswerText
			sa.MyAnswerImage = sub.AnswerImage
			sa.SubmissionID = sub.ID
		}

		result = append(result, sa)
	}

	return utils.Success(ctx, result, "تم جلب الواجبات")
}

// ─── Student: Submit Assignment ───
func (c *AssignmentController) Submit(ctx ghttp.Context) ghttp.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil || student.ID == 0 {
		return utils.Error(ctx, 401, "يرجى تسجيل الدخول", nil)
	}

	assignmentID := ctx.Request().InputInt("assignment_id")
	answerText := ctx.Request().Input("answer_text")

	if assignmentID == 0 {
		return utils.Error(ctx, 400, "الواجب مطلوب", nil)
	}

	// Check assignment exists
	var assignment models.Assignment
	if err := facades.Orm().Query().Where("id = ?", assignmentID).First(&assignment); err != nil || assignment.ID == 0 {
		return utils.Error(ctx, 404, "الواجب غير موجود", nil)
	}

	// Check not already submitted
	var existing models.AssignmentSubmission
	facades.Orm().Query().Where("assignment_id = ? AND student_id = ?", assignmentID, student.ID).First(&existing)
	if existing.ID > 0 {
		return utils.Error(ctx, 409, "لقد قمت بتسليم هذا الواجب مسبقاً", nil)
	}

	// Handle image upload or direct URL
	var imagePath string
	if ctx.Request().HasFile("answer_image") {
		file, err := ctx.Request().File("answer_image")
		if err == nil && file != nil {
			ext := strings.ToLower(filepath.Ext(file.GetClientOriginalName()))
			allowed := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".pdf": true}
			if !allowed[ext] {
				return utils.Error(ctx, 400, "نوع الملف غير مدعوم. الأنواع المسموحة: jpg, png, webp, pdf", nil)
			}

			filename := fmt.Sprintf("assignment_%d_%d_%d%s", assignmentID, student.ID, time.Now().Unix(), ext)
			savePath := "storage/assignments/" + filename
			if _, storeErr := file.Store("assignments/" + filename); storeErr != nil {
				fmt.Printf("[Assignment] File upload error: %v\n", storeErr)
			}
			imagePath = savePath
		}
	} else if ctx.Request().Input("answer_image") != "" {
		// Use direct URL (e.g. from Cloudinary)
		imagePath = ctx.Request().Input("answer_image")
	}

	submission := models.AssignmentSubmission{
		AssignmentID: uint(assignmentID),
		StudentID:    student.ID,
		AnswerText:   answerText,
		AnswerImage:  imagePath,
		Status:       "pending",
	}

	if err := facades.Orm().Query().Create(&submission); err != nil {
		return utils.Error(ctx, 500, "فشل تسليم الواجب", err.Error())
	}

	return utils.Success(ctx, submission, "تم تسليم الواجب بنجاح ✅")
}

// ─── Instructor: Delete Assignment ───
func (c *AssignmentController) Delete(ctx ghttp.Context) ghttp.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, 401, "غير مصرح", nil)
	}

	assignmentID := ctx.Request().Route("id")

	var assignment models.Assignment
	facades.Orm().Query().Where("id = ?", assignmentID).First(&assignment)

	if assignment.ID == 0 {
		return utils.Error(ctx, 404, "الواجب غير موجود", nil)
	}

	facades.Orm().Query().Delete(&assignment)

	return utils.Success(ctx, nil, "تم حذف الواجب")
}
