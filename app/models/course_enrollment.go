package models

import (
	"time"

	"github.com/goravel/framework/database/orm"
)

type CourseEnrollment struct {
	orm.Model
	CourseID      uint       `gorm:"not null" json:"course_id"`
	StudentID     uint       `gorm:"not null" json:"student_id"`
	AmountPaid    float64    `gorm:"type:decimal(10,2);default:0" json:"amount_paid"`
	PaymentMethod string     `gorm:"default:free" json:"payment_method"` // free, wallet, manual
	Status        string     `gorm:"default:active" json:"status"`       // active, expired, refunded
	EnrolledAt    time.Time  `json:"enrolled_at"`
	ExpiresAt     *time.Time `json:"expires_at"`
}

func (CourseEnrollment) TableName() string {
	return "tenant_course_enrollments"
}
