package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260307221000AddEnrolledCourseIdsToStudentsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260307221000AddEnrolledCourseIdsToStudentsTable) Signature() string {
	return "20260307221000_add_enrolled_course_ids_to_students_table"
}

// Up Run the migrations.
func (r *M20260307221000AddEnrolledCourseIdsToStudentsTable) Up() error {
	return facades.Schema().Table("students", func(table schema.Blueprint) {
		table.Json("enrolled_course_ids").Nullable()
	})
}

// Down Reverse the migrations.
func (r *M20260307221000AddEnrolledCourseIdsToStudentsTable) Down() error {
	return facades.Schema().Table("students", func(table schema.Blueprint) {
		table.DropColumn("enrolled_course_ids")
	})
}
