package controllers

import (
	"context"
	"fmt"
	"time"

	"github.com/goravel/framework/contracts/http"
	"go.mongodb.org/mongo-driver/bson"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/utils"
)

type AnalyticsController struct{}

func NewAnalyticsController() *AnalyticsController {
	return &AnalyticsController{}
}

// GetDashboardSummary provides a consolidated object for the main instructor dashboard
func (c *AnalyticsController) GetDashboardSummary(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, http.StatusUnauthorized, "غير مصرح لك بالدخول", nil)
	}

	// 1. Get Tenant ID
	var tenant models.Tenant
	facades.Orm().Query().Where("instructor_id = ?", instructor.ID).First(&tenant)
	if tenant.ID == 0 {
		return utils.Error(ctx, http.StatusNotFound, "لم يتم العثور على منصة تابعة لك", nil)
	}

	tID := tenant.ID

	// 2. Fetch Basic Counts
	totalStudents, _ := facades.Orm().Query().Table("students").Where("tenant_id = ?", tID).Count()

	var courses []models.Course
	facades.Orm().Query().Where("tenant_id = ?", tID).Find(&courses)
	totalCourses := int64(len(courses))

	var courseIDs []uint
	for _, c := range courses {
		courseIDs = append(courseIDs, c.ID)
	}

	var totalRevenue float64 = 0
	if len(courseIDs) > 0 {
		facades.Orm().Query().Table("tenant_course_enrollments").
			Where("course_id IN ?", courseIDs).
			Where("status = ?", "active").
			Select("COALESCE(SUM(amount_paid), 0)").Scan(&totalRevenue)
	}
	
	var totalExams int64 = 0
	if len(courseIDs) > 0 {
		totalExams, _ = facades.Orm().Query().Table("exams").
			Where("course_id IN ?", courseIDs).
			Count()
	}

	// 3. Active Live Sessions from Mongo
	var activeSessionsCount int64 = 0
	if database.MongoClient != nil {
		col := database.MongoClient.Database("ofoq").Collection("live_sessions")
		count, err := col.CountDocuments(context.Background(), bson.M{
			"tenant_id": fmt.Sprintf("%d", tID),
			"status":    "active",
		})
		if err == nil {
			activeSessionsCount = count
		}
	}

	// 4. Registration Trend (Last 7 Days)
	type TrendItem struct {
		Date  string `json:"date"`
		Count int64  `json:"count"`
	}
	var regTrend []TrendItem
	now := time.Now()
	for i := 6; i >= 0; i-- {
		day := now.AddDate(0, 0, -i)
		dateStr := day.Format("2006-01-02")
		displayDate := day.Format("01/02")

		count, _ := facades.Orm().Query().Table("students").
			Where("tenant_id = ?", tID).
			Where("created_at >= ?", dateStr+" 00:00:00").
			Where("created_at <= ?", dateStr+" 23:59:59").
			Count()

		regTrend = append(regTrend, TrendItem{Date: displayDate, Count: count})
	}

	// 5. Build Summary Object
	summary := map[string]any{
		"counts": map[string]any{
			"students":             totalStudents,
			"courses":              totalCourses,
			"exams":                totalExams,
			"active_live_sessions": activeSessionsCount,
			"revenue":              totalRevenue,
		},
		"trends": map[string]any{
			"registrations": regTrend,
		},
		"instructor": map[string]any{
			"name": instructor.Name,
		},
		"platform": map[string]any{
			"name": tenant.Name,
			"slug": tenant.Slug,
		},
	}

	return utils.Success(ctx, summary, "تم جلب إحصائيات لوحة التحكم")
}

// GetVideoAnalytics provides data for heatmaps and video progress charts
func (c *AnalyticsController) GetVideoAnalytics(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, http.StatusUnauthorized, "غير مصرح لك", nil)
	}

	var tenant models.Tenant
	facades.Orm().Query().Where("instructor_id = ?", instructor.ID).First(&tenant)
	if tenant.ID == 0 {
		return utils.Error(ctx, http.StatusNotFound, "المنصة غير موجودة", nil)
	}

	// 1. Get all students of this tenant
	var studentIDs []uint
	facades.Orm().Query().Table("students").Where("tenant_id = ?", tenant.ID).Pluck("id", &studentIDs)

	if len(studentIDs) == 0 {
		return utils.Success(ctx, map[string]any{
			"heatmap": []any{},
			"top_lessons": []any{},
			"stats": map[string]any{"total_watches": 0, "completions": 0},
		}, "لا يوجد بيانات حالياً")
	}

	// 2. Fetch Progress Data
	var progress []models.LessonProgress
	facades.Orm().Query().Where("student_id IN ?", studentIDs).Find(&progress)

	// Heatmap: Day of Week (0-6) vs Hour of Day (0-23)
	// We use UpdatedAt as a proxy for activity
	heatmapData := make(map[string]int) // key: "day-hour"
	
	// Stats
	totalCompletions := 0
	lessonWatchCount := make(map[uint]int)

	for _, p := range progress {
		if p.IsCompleted {
			totalCompletions++
		}
		lessonWatchCount[p.LessonID]++

		// Activity point
		t := p.UpdatedAt.StdTime() // تم التعديل هنا
		key := fmt.Sprintf("%d-%d", t.Weekday(), t.Hour())
		heatmapData[key]++
	}

	// Format heatmap for frontend (Array of {day, hour, value})
	var formattedHeatmap []map[string]any
	for d := 0; d < 7; d++ {
		for h := 0; h < 24; h++ {
			key := fmt.Sprintf("%d-%d", d, h)
			val := heatmapData[key]
			formattedHeatmap = append(formattedHeatmap, map[string]any{
				"day":   d,
				"hour":  h,
				"value": val,
			})
		}
	}

	// Top Lessons
	type LessonStat struct {
		Name  string `json:"name"`
		Views int    `json:"views"`
	}
	var topLessons []LessonStat
	// Fetch lesson names
	var lessons []models.CourseLesson
	var lIDs []uint
	for id := range lessonWatchCount {
		lIDs = append(lIDs, id)
	}
	if len(lIDs) > 0 {
		facades.Orm().Query().Where("id IN ?", lIDs).Find(&lessons)
	}
	
	for _, l := range lessons {
		topLessons = append(topLessons, LessonStat{
			Name:  l.Title,
			Views: lessonWatchCount[l.ID],
		})
	}

	return utils.Success(ctx, map[string]any{
		"heatmap":     formattedHeatmap,
		"top_lessons": topLessons,
		"summary": map[string]any{
			"total_progress_records": len(progress),
			"total_completions":      totalCompletions,
		},
	}, "تم جلب بيانات التحليلات")
}

// GetAdvancedReports returns comprehensive analytics for the advanced reports page
func (c *AnalyticsController) GetAdvancedReports(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, 401, "غير مصرح", nil)
	}

	var tenant models.Tenant
	facades.Orm().Query().Where("instructor_id = ?", instructor.ID).First(&tenant)
	if tenant.ID == 0 {
		return utils.Error(ctx, 404, "المنصة غير موجودة", nil)
	}

	tID := tenant.ID
	now := time.Now()

	// ─── 1. Revenue Data (last 30 days) ───
	type DayData struct {
		Date  string  `json:"date"`
		Value float64 `json:"value"`
	}

	var courses []models.Course
	facades.Orm().Query().Where("tenant_id = ?", tID).Find(&courses)
	var courseIDs []any
	for _, c := range courses {
		courseIDs = append(courseIDs, c.ID)
	}

	var revenueTrend []DayData
	var totalRevenue float64
	for i := 29; i >= 0; i-- {
		day := now.AddDate(0, 0, -i)
		dateStr := day.Format("2006-01-02")
		displayDate := day.Format("01/02")
		var dayRevenue float64
		if len(courseIDs) > 0 {
			facades.Orm().Query().Table("tenant_course_enrollments").
				Where("course_id IN ?", courseIDs).
				Where("created_at >= ?", dateStr+" 00:00:00").
				Where("created_at <= ?", dateStr+" 23:59:59").
				Select("COALESCE(SUM(amount_paid), 0)").Scan(&dayRevenue)
		}
		totalRevenue += dayRevenue
		revenueTrend = append(revenueTrend, DayData{Date: displayDate, Value: dayRevenue})
	}

	// ─── 2. Student Registration Trend (last 30 days) ───
	var regTrend []DayData
	var totalStudents int64
	totalStudents, _ = facades.Orm().Query().Table("students").Where("tenant_id = ?", tID).Count()

	for i := 29; i >= 0; i-- {
		day := now.AddDate(0, 0, -i)
		dateStr := day.Format("2006-01-02")
		displayDate := day.Format("01/02")
		count, _ := facades.Orm().Query().Table("students").
			Where("tenant_id = ?", tID).
			Where("created_at >= ?", dateStr+" 00:00:00").
			Where("created_at <= ?", dateStr+" 23:59:59").
			Count()
		regTrend = append(regTrend, DayData{Date: displayDate, Value: float64(count)})
	}

	// ─── 3. Top Courses by Enrollment ───
	type CourseData struct {
		Name        string  `json:"name"`
		Enrollments int64   `json:"enrollments"`
		Revenue     float64 `json:"revenue"`
	}
	var topCourses []CourseData
	for _, course := range courses {
		enrollCount, _ := facades.Orm().Query().Table("tenant_course_enrollments").
			Where("course_id = ? AND status = ?", course.ID, "active").Count()
		var courseRevenue float64
		facades.Orm().Query().Table("tenant_course_enrollments").
			Where("course_id = ? AND status = ?", course.ID, "active").
			Select("COALESCE(SUM(amount_paid), 0)").Scan(&courseRevenue)
		topCourses = append(topCourses, CourseData{
			Name: course.Title, Enrollments: enrollCount, Revenue: courseRevenue,
		})
	}

	// ─── 4. Exam Performance ───
	type ExamData struct {
		Name       string  `json:"name"`
		Attempts   int64   `json:"attempts"`
		AvgScore   float64 `json:"avg_score"`
		PassRate   float64 `json:"pass_rate"`
	}
	var examStats []ExamData
	if len(courseIDs) > 0 {
		var exams []models.Exam
		facades.Orm().Query().Where("course_id IN ?", courseIDs).Find(&exams)

		for _, exam := range exams {
			attempts, _ := facades.Orm().Query().Table("exam_attempts").
				Where("exam_id = ?", exam.ID).Count()

			var avgScore float64
			facades.Orm().Query().Table("exam_attempts").
				Where("exam_id = ?", exam.ID).
				Select("COALESCE(AVG(score), 0)").Scan(&avgScore)

			var passCount int64
			passCount, _ = facades.Orm().Query().Table("exam_attempts").
				Where("exam_id = ? AND score >= ?", exam.ID, 50).Count()

			passRate := float64(0)
			if attempts > 0 {
				passRate = float64(passCount) / float64(attempts) * 100
			}

			examStats = append(examStats, ExamData{
				Name: exam.Title, Attempts: attempts, AvgScore: avgScore, PassRate: passRate,
			})
		}
	}

	// ─── 5. Attendance Stats ───
	var totalSessions int64
	totalSessions, _ = facades.Orm().Query().Table("attendance_sessions").
		Where("tenant_id = ?", tID).Count()

	var totalAttendance int64
	totalAttendance, _ = facades.Orm().Query().Raw(
		"SELECT COUNT(*) FROM offline_attendance oa JOIN attendance_sessions s ON oa.attendance_session_id = s.id WHERE s.tenant_id = ?", tID,
	).Count()

	// Per-session attendance
	type SessionStat struct {
		Name  string `json:"name"`
		Date  string `json:"date"`
		Count int64  `json:"count"`
	}
	var sessions []models.AttendanceSession
	facades.Orm().Query().Where("tenant_id = ?", tID).OrderByDesc("created_at").Limit(20).Get(&sessions)
	var sessionStats []SessionStat
	for _, s := range sessions {
		cnt, _ := facades.Orm().Query().Table("offline_attendance").
			Where("attendance_session_id = ?", s.ID).Count()
		sessionStats = append(sessionStats, SessionStat{Name: s.Name, Date: s.Date, Count: cnt})
	}

	// ─── 6. Lesson Progress / Video Stats ───
	var studentIDs []any
	facades.Orm().Query().Table("students").Where("tenant_id = ?", tID).Pluck("id", &studentIDs)

	var totalViews int64
	var totalCompletions int64
	if len(studentIDs) > 0 {
		totalViews, _ = facades.Orm().Query().Table("lesson_progress").
			Where("student_id IN ?", studentIDs).Count()
		totalCompletions, _ = facades.Orm().Query().Table("lesson_progress").
			Where("student_id IN ?", studentIDs).
			Where("is_completed = ?", true).Count()
	}

	// Top Watched Lessons
	type LessonViews struct {
		Name  string `json:"name"`
		Views int64  `json:"views"`
	}
	var topLessons []LessonViews
	if len(studentIDs) > 0 {
		type LessonCount struct {
			LessonID uint  `json:"lesson_id"`
			Total    int64 `json:"total"`
		}
		var lessonCounts []LessonCount
		facades.Orm().Query().Raw(
			"SELECT lesson_id, COUNT(*) as total FROM lesson_progress WHERE student_id IN ? GROUP BY lesson_id ORDER BY total DESC LIMIT 10",
			studentIDs,
		).Scan(&lessonCounts)

		for _, lc := range lessonCounts {
			var lesson models.CourseLesson
			facades.Orm().Query().Where("id = ?", lc.LessonID).First(&lesson)
			topLessons = append(topLessons, LessonViews{Name: lesson.Title, Views: lc.Total})
		}
	}

	return utils.Success(ctx, map[string]any{
		"overview": map[string]any{
			"total_students":   totalStudents,
			"total_courses":    len(courses),
			"total_revenue":    totalRevenue,
			"total_exams":      len(examStats),
			"total_views":      totalViews,
			"total_completions": totalCompletions,
		},
		"revenue_trend":    revenueTrend,
		"registration_trend": regTrend,
		"top_courses":      topCourses,
		"exam_stats":       examStats,
		"attendance": map[string]any{
			"total_sessions":   totalSessions,
			"total_records":    totalAttendance,
			"session_details":  sessionStats,
		},
		"top_lessons":      topLessons,
		"platform_name":    tenant.Name,
	}, "تم جلب التقارير المتقدمة")
}