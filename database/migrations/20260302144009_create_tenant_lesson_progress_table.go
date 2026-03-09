package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302144009CreateTenantLessonProgressTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302144009CreateTenantLessonProgressTable) Signature() string {
	return "20260302144009_create_tenant_lesson_progress_table"
}

// Up Run the migrations.
func (r *M20260302144009CreateTenantLessonProgressTable) Up() error {
	if !facades.Schema().HasTable("tenant_lesson_progress") {
		return facades.Schema().Create("tenant_lesson_progress", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("student_id")
			table.UnsignedBigInteger("lesson_id")
			table.Boolean("is_completed").Default(false)
			table.Integer("progress_seconds").Default(0) // for video progress
			table.TimestampTz("completed_at").Nullable()
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302144009CreateTenantLessonProgressTable) Down() error {
	return facades.Schema().DropIfExists("tenant_lesson_progress")
}
