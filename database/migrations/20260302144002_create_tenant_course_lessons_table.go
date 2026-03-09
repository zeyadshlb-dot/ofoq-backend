package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302144002CreateTenantCourseLessonsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302144002CreateTenantCourseLessonsTable) Signature() string {
	return "20260302144002_create_tenant_course_lessons_table"
}

// Up Run the migrations.
func (r *M20260302144002CreateTenantCourseLessonsTable) Up() error {
	if !facades.Schema().HasTable("tenant_course_lessons") {
		return facades.Schema().Create("tenant_course_lessons", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("chapter_id")
			table.String("title")
			table.String("type") // video, pdf, exam
			// Video fields
			table.String("video_url").Nullable()
			table.Integer("video_duration_seconds").Default(0).Nullable()
			// PDF fields
			table.String("pdf_path").Nullable()
			// Exam reference
			table.UnsignedBigInteger("exam_id").Nullable()
			// Common
			table.Integer("order_index").Default(0)
			table.Boolean("is_free_preview").Default(false)
			table.String("status").Default("active") // active, hidden
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302144002CreateTenantCourseLessonsTable) Down() error {
	return facades.Schema().DropIfExists("tenant_course_lessons")
}
