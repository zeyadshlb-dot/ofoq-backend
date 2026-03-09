package models

import (
	"github.com/goravel/framework/database/orm"
)

type OfflineAttendance struct {
	orm.Model
	AttendanceSessionID uint   `json:"attendance_session_id"`
	StudentID           uint   `json:"student_id"`
	Status              string `json:"status"`
}

func (OfflineAttendance) TableName() string {
	return "offline_attendance"
}
