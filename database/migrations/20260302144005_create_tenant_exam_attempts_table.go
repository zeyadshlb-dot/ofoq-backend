package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302144005CreateTenantExamAttemptsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302144005CreateTenantExamAttemptsTable) Signature() string {
	return "20260302144005_create_tenant_exam_attempts_table"
}

// Up Run the migrations.
func (r *M20260302144005CreateTenantExamAttemptsTable) Up() error {
	if !facades.Schema().HasTable("tenant_exam_attempts") {
		return facades.Schema().Create("tenant_exam_attempts", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("exam_id")
			table.UnsignedBigInteger("student_id")
			table.Decimal("score").Default(0)
			table.Decimal("total_points").Default(0)
			table.Decimal("percentage").Default(0)
			table.Boolean("passed").Default(false)
			table.String("status").Default("in_progress") // in_progress, submitted, graded
			table.TimestampTz("started_at")
			table.TimestampTz("submitted_at").Nullable()
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302144005CreateTenantExamAttemptsTable) Down() error {
	return facades.Schema().DropIfExists("tenant_exam_attempts")
}
