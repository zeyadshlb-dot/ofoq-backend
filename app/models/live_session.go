package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type LiveSessionParticipant struct {
	StudentID             string     `bson:"student_id" json:"student_id"`
	JoinedAt              time.Time  `bson:"joined_at" json:"joined_at"`
	LeftAt                *time.Time `bson:"left_at" json:"left_at"`
	TotalWatchTimeSeconds int        `bson:"total_watch_time_seconds" json:"total_watch_time_seconds"`
}

type LiveSessionEventLog struct {
	Time   string `bson:"time" json:"time"`
	User   string `bson:"user" json:"user"`
	Action string `bson:"action" json:"action"`
}

type LiveSession struct {
	ID                   primitive.ObjectID       `bson:"_id,omitempty" json:"id"`
	SessionID            string                   `bson:"session_id" json:"session_id"` // A friendly or generated ID for the session
	TenantID             string                   `bson:"tenant_id" json:"tenant_id"`
	LessonID             uint                     `bson:"lesson_id" json:"lesson_id"` // To link with CourseLesson
	Status               string                   `bson:"status" json:"status"`       // active, ended
	StartedAt            time.Time                `bson:"started_at" json:"started_at"`
	EndedAt              *time.Time               `bson:"ended_at" json:"ended_at"`
	MaxConcurrentViewers int                      `bson:"max_concurrent_viewers" json:"max_concurrent_viewers"`
	Participants         []LiveSessionParticipant `bson:"participants" json:"participants"`
	EventLogs            []LiveSessionEventLog    `bson:"event_logs" json:"event_logs"`
}
