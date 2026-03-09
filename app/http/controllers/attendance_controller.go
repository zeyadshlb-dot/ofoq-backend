package controllers

import (
	"encoding/json"
	"fmt"
	"goravel/app/facades"
	"goravel/app/models"

	"github.com/goravel/framework/contracts/http"
)

type AttendanceController struct{}

func (c *AttendanceController) resolveTenantID(ctx http.Context) uint {
	tID := ctx.Request().InputInt("tenant_id")
	if tID != 0 {
		return uint(tID)
	}
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err == nil && instructor.ID != 0 {
		var tenant models.Tenant
		if err := facades.Orm().Query().Where("instructor_id = ?", instructor.ID).First(&tenant); err == nil {
			return tenant.ID
		}
	}
	return 0
}

func NewAttendanceController() *AttendanceController {
	return &AttendanceController{}
}

// GetSessions lists all attendance sessions for the current tenant
func (c *AttendanceController) GetSessions(ctx http.Context) http.Response {
	var sessions []models.AttendanceSession
	tenantID := c.resolveTenantID(ctx)

	err := facades.Orm().Query().Where("tenant_id = ?", tenantID).OrderByDesc("created_at").Get(&sessions)
	if err != nil {
		return ctx.Response().Json(500, http.Json{"error": "Failed to fetch sessions"})
	}

	return ctx.Response().Json(200, http.Json{"data": sessions})
}

// CreateSession creates a new attendance session
func (c *AttendanceController) CreateSession(ctx http.Context) http.Response {
	tenantID := c.resolveTenantID(ctx)
	name := ctx.Request().Input("name")
	date := ctx.Request().Input("date")

	session := models.AttendanceSession{
		TenantID: tenantID,
		Name:     name,
		Date:     date,
	}

	err := facades.Orm().Query().Create(&session)
	if err != nil {
		return ctx.Response().Json(500, http.Json{"error": "Failed to create session"})
	}

	return ctx.Response().Json(201, http.Json{"message": "Session created successfully", "data": session})
}

// GetRecords lists all attendees for a specific session
func (c *AttendanceController) GetRecords(ctx http.Context) http.Response {
	sessionID := ctx.Request().Route("id")
	tenantID := c.resolveTenantID(ctx)

	var session models.AttendanceSession
	if err := facades.Orm().Query().Where("id = ? AND tenant_id = ?", sessionID, tenantID).FirstOrFail(&session); err != nil {
		return ctx.Response().Json(404, http.Json{"error": "Session not found"})
	}

	var records []models.OfflineAttendance
	err := facades.Orm().Query().Where("attendance_session_id = ?", sessionID).Get(&records)
	if err != nil {
		return ctx.Response().Json(500, http.Json{"error": "Failed to fetch records"})
	}

	// Fetch student names for context
	var students []models.Student
	if len(records) > 0 {
		var studentIDs []any
		for _, r := range records {
			studentIDs = append(studentIDs, r.StudentID)
		}
		facades.Orm().Query().WhereIn("id", studentIDs).Get(&students)
	}

	result := []map[string]any{}
	for _, r := range records {
		name := "Unknown"
		for _, s := range students {
			if s.ID == r.StudentID {
				name = s.Name
				break
			}
		}
		result = append(result, map[string]any{
			"id": r.ID,
			"student_id": r.StudentID,
			"student_name": name,
			"status": r.Status,
			"created_at": r.CreatedAt,
		})
	}

	return ctx.Response().Json(200, http.Json{"data": result})
}

// ScanQR records an attendance from a QR payload
func (c *AttendanceController) ScanQR(ctx http.Context) http.Response {
	tenantID := c.resolveTenantID(ctx)
	sessionIDStr := ctx.Request().Input("session_id")
	qrPayload := ctx.Request().Input("qr_payload")

	fmt.Printf("[ScanQR] tenantID=%d sessionID=%s payload=%s\n", tenantID, sessionIDStr, qrPayload)

	if tenantID == 0 {
		return ctx.Response().Json(401, http.Json{"error": "لم يتم التعرف على المستخدم. يرجى تسجيل الدخول مجدداً."})
	}
	if sessionIDStr == "" {
		return ctx.Response().Json(400, http.Json{"error": "session_id مطلوب"})
	}
	if qrPayload == "" {
		return ctx.Response().Json(400, http.Json{"error": "qr_payload مطلوب"})
	}

	// Verify session exists and belongs to tenant
	var session models.AttendanceSession
	if err := facades.Orm().Query().Where("id = ? AND tenant_id = ?", sessionIDStr, tenantID).First(&session); err != nil || session.ID == 0 {
		fmt.Printf("[ScanQR] Session not found: id=%s tenant=%d err=%v\n", sessionIDStr, tenantID, err)
		return ctx.Response().Json(404, http.Json{"error": "الجلسة غير موجودة أو لا تنتمي لحسابك"})
	}

	// Parse QR Payload. Expected: {"type": "attendance", "student_id": X}
	var payload struct {
		Type      string `json:"type"`
		StudentID uint   `json:"student_id"`
	}

	if err := json.Unmarshal([]byte(qrPayload), &payload); err != nil {
		fmt.Printf("[ScanQR] JSON parse error: %v | raw: %s\n", err, qrPayload)
		return ctx.Response().Json(400, http.Json{"error": "QR code غير صالح - تنسيق خاطئ"})
	}

	fmt.Printf("[ScanQR] Parsed payload: type=%s studentID=%d\n", payload.Type, payload.StudentID)

	if payload.Type != "attendance" || payload.StudentID == 0 {
		return ctx.Response().Json(400, http.Json{"error": "QR code غير معرّف أو ليس بطاقة حضور"})
	}

	// Check if already recorded
	var existing models.OfflineAttendance
	checkErr := facades.Orm().Query().Where("attendance_session_id = ? AND student_id = ?", session.ID, payload.StudentID).First(&existing)

	if checkErr == nil && existing.ID > 0 {
		return ctx.Response().Json(409, http.Json{"error": "تم تسجيل حضور هذا الطالب مسبقاً في هذه الجلسة"})
	}

	// Ensure the student exists within this tenant
	var student models.Student
	if err := facades.Orm().Query().Where("id = ? AND tenant_id = ?", payload.StudentID, tenantID).First(&student); err != nil || student.ID == 0 {
		fmt.Printf("[ScanQR] Student not found: id=%d tenant=%d\n", payload.StudentID, tenantID)
		return ctx.Response().Json(404, http.Json{"error": "الطالب غير موجود في منصتك"})
	}

	// Create Attendance Record
	record := models.OfflineAttendance{
		AttendanceSessionID: session.ID,
		StudentID:           student.ID,
		Status:              "present",
	}

	if err := facades.Orm().Query().Create(&record); err != nil {
		fmt.Printf("[ScanQR] Create record error: %v\n", err)
		return ctx.Response().Json(500, http.Json{"error": "فشل تسجيل الحضور في قاعدة البيانات"})
	}

	return ctx.Response().Json(200, http.Json{
		"message":      "تم تسجيل الحضور بنجاح",
		"student_name": student.Name,
	})
}

// GetStudentRecords returns attendance records for the logged-in student
func (c *AttendanceController) GetStudentRecords(ctx http.Context) http.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil || student.ID == 0 {
		return ctx.Response().Json(401, http.Json{"error": "يرجى تسجيل الدخول"})
	}

	var records []models.OfflineAttendance
	if err := facades.Orm().Query().Where("student_id = ?", student.ID).OrderByDesc("created_at").Get(&records); err != nil {
		return ctx.Response().Json(500, http.Json{"error": "فشل جلب السجلات"})
	}

	// Get session names
	result := []map[string]any{}
	for _, r := range records {
		var session models.AttendanceSession
		facades.Orm().Query().Where("id = ?", r.AttendanceSessionID).First(&session)
		result = append(result, map[string]any{
			"id":           r.ID,
			"session_name": session.Name,
			"session_date": session.Date,
			"status":       r.Status,
			"created_at":   r.CreatedAt,
		})
	}

	return ctx.Response().Json(200, http.Json{"data": result})
}
