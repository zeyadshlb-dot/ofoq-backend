package controllers

import (
	"fmt"

	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
)

type CourseScheduleController struct{}

func NewCourseScheduleController() *CourseScheduleController {
	return &CourseScheduleController{}
}

// GetSchedule returns the full weekly schedule for a tenant/stage
func (r *CourseScheduleController) GetSchedule(ctx http.Context) http.Response {
	tID := ctx.Request().QueryInt("tenant_id")
	if tID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "tenant_id is required"})
	}

	stageID := ctx.Request().QueryInt("educational_stage_id")

	query := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("tenant_id = ?", tID)
	if stageID > 0 {
		query = query.Where("educational_stage_id = ?", stageID)
	}

	var schedules []models.CourseSchedule
	query.Order("order_index asc").Find(&schedules)

	// Group by day
	days := []string{"saturday", "sunday", "monday", "tuesday", "wednesday", "thursday", "friday"}
	grouped := make(map[string][]map[string]any)
	for _, day := range days {
		grouped[day] = []map[string]any{}
	}

	for _, s := range schedules {
		var course models.Course
		facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", s.CourseID).First(&course)

		grouped[s.DayOfWeek] = append(grouped[s.DayOfWeek], map[string]any{
			"id":              s.ID,
			"course_id":       s.CourseID,
			"course_title":    course.Title,
			"day_of_week":     s.DayOfWeek,
			"start_time":      s.StartTime,
			"end_time":        s.EndTime,
			"instructor_name": s.InstructorName,
			"location":        s.Location,
			"order_index":     s.OrderIndex,
			"status":          s.Status,
		})
	}

	return ctx.Response().Json(http.StatusOK, map[string]any{
		"tenant_id":            tID,
		"educational_stage_id": stageID,
		"schedule":             grouped,
	})
}

// StoreSchedule creates a new schedule entry
func (r *CourseScheduleController) StoreSchedule(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	tID := ctx.Request().InputInt("tenant_id")
	stageID := ctx.Request().InputInt("educational_stage_id")
	courseID := ctx.Request().InputInt("course_id")
	dayOfWeek := ctx.Request().Input("day_of_week")

	if tID == 0 || stageID == 0 || courseID == 0 || dayOfWeek == "" {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{
			"error": "tenant_id, educational_stage_id, course_id, and day_of_week are required",
		})
	}

	validDays := map[string]bool{
		"saturday": true, "sunday": true, "monday": true,
		"tuesday": true, "wednesday": true, "thursday": true, "friday": true,
	}
	if !validDays[dayOfWeek] {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{
			"error": "day_of_week must be: saturday, sunday, monday, tuesday, wednesday, thursday, friday",
		})
	}

	schedule := models.CourseSchedule{
		TenantID:           uint(tID),
		EducationalStageID: uint(stageID),
		CourseID:           uint(courseID),
		DayOfWeek:          dayOfWeek,
		StartTime:          ctx.Request().Input("start_time"),
		EndTime:            ctx.Request().Input("end_time"),
		InstructorName:     ctx.Request().Input("instructor_name"),
		Location:           ctx.Request().Input("location"),
		OrderIndex:         ctx.Request().InputInt("order_index", 0),
		Status:             ctx.Request().Input("status", "active"),
	}

	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Create(&schedule); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	return ctx.Response().Json(http.StatusCreated, schedule)
}

// UpdateSchedule updates a schedule entry
func (r *CourseScheduleController) UpdateSchedule(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	var schedule models.CourseSchedule
	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", id).First(&schedule); err != nil {
		return ctx.Response().Json(http.StatusNotFound, map[string]any{"error": "Schedule entry not found"})
	}

	if v := ctx.Request().Input("day_of_week"); v != "" {
		schedule.DayOfWeek = v
	}
	if v := ctx.Request().Input("start_time"); v != "" {
		schedule.StartTime = v
	}
	if v := ctx.Request().Input("end_time"); v != "" {
		schedule.EndTime = v
	}
	if v := ctx.Request().Input("instructor_name"); v != "" {
		schedule.InstructorName = v
	}
	if v := ctx.Request().Input("location"); v != "" {
		schedule.Location = v
	}
	if ctx.Request().Input("order_index") != "" {
		schedule.OrderIndex = ctx.Request().InputInt("order_index")
	}
	if v := ctx.Request().Input("status"); v != "" {
		schedule.Status = v
	}
	if ctx.Request().Input("course_id") != "" {
		schedule.CourseID = uint(ctx.Request().InputInt("course_id"))
	}

	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Save(&schedule)
	return ctx.Response().Json(http.StatusOK, schedule)
}

// DestroySchedule deletes a schedule entry
func (r *CourseScheduleController) DestroySchedule(ctx http.Context) http.Response {
	id := ctx.Request().RouteInt("id")
	var schedule models.CourseSchedule
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("id = ?", id).Delete(&schedule)
	return ctx.Response().Json(http.StatusOK, map[string]any{"message": "Schedule entry deleted"})
}

// AutoGenerateSchedule auto-generates a course schedule table for a tenant/stage
func (r *CourseScheduleController) AutoGenerateSchedule(ctx http.Context) http.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return ctx.Response().Json(http.StatusUnauthorized, map[string]any{"error": "Instructor only"})
	}

	tID := ctx.Request().InputInt("tenant_id")
	stageID := ctx.Request().InputInt("educational_stage_id")
	if tID == 0 || stageID == 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{
			"error": "tenant_id and educational_stage_id are required",
		})
	}

	// Get all active courses for this stage
	var courses []models.Course
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).
		Where("tenant_id = ? AND educational_stage_id = ? AND status = ?", tID, stageID, "active").
		Order("order_index asc").
		Find(&courses)

	if len(courses) == 0 {
		return ctx.Response().Json(http.StatusBadRequest, map[string]any{"error": "No active courses found for this stage"})
	}

	// Delete existing schedule for this stage
	clearExisting := ctx.Request().InputBool("clear_existing", true)
	if clearExisting {
		facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Where("tenant_id = ? AND educational_stage_id = ?", tID, stageID).Delete(&models.CourseSchedule{})
	}

	// Distribute courses across working days (Saturday to Thursday)
	workingDays := []string{"saturday", "sunday", "monday", "tuesday", "wednesday", "thursday"}
	defaultStartTime := ctx.Request().Input("default_start_time", "09:00")
	lessonDuration := ctx.Request().InputInt("lesson_duration_minutes", 60)

	var created []models.CourseSchedule
	dayIndex := 0
	orderIndex := 0

	for _, course := range courses {
		day := workingDays[dayIndex%len(workingDays)]

		// Calculate end time
		startHour := 9
		startMin := 0
		// parse start time
		if len(defaultStartTime) >= 5 {
			fmt.Sscanf(defaultStartTime, "%d:%d", &startHour, &startMin)
		}

		// Offset by order within same day
		slotsOnDay := 0
		for _, s := range created {
			if s.DayOfWeek == day {
				slotsOnDay++
			}
		}

		actualStartMin := startMin + (slotsOnDay * lessonDuration)
		actualStartHour := startHour + (actualStartMin / 60)
		actualStartMin = actualStartMin % 60

		actualEndMin := actualStartMin + lessonDuration
		actualEndHour := actualStartHour + (actualEndMin / 60)
		actualEndMin = actualEndMin % 60

		startTime := fmt.Sprintf("%02d:%02d", actualStartHour, actualStartMin)
		endTime := fmt.Sprintf("%02d:%02d", actualEndHour, actualEndMin)

		schedule := models.CourseSchedule{
			TenantID:           uint(tID),
			EducationalStageID: uint(stageID),
			CourseID:           course.ID,
			DayOfWeek:          day,
			StartTime:          startTime,
			EndTime:            endTime,
			InstructorName:     "",
			Location:           "online",
			OrderIndex:         orderIndex,
			Status:             "active",
		}

		if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Create(&schedule); err == nil {
			created = append(created, schedule)
		}

		dayIndex++
		orderIndex++
	}

	return ctx.Response().Json(http.StatusCreated, map[string]any{
		"message":   fmt.Sprintf("Auto-generated %d schedule entries", len(created)),
		"schedules": created,
	})
}
