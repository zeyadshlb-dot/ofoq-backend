package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302144008CreateTenantCourseSchedulesTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302144008CreateTenantCourseSchedulesTable) Signature() string {
	return "20260302144008_create_tenant_course_schedules_table"
}

// Up Run the migrations.
func (r *M20260302144008CreateTenantCourseSchedulesTable) Up() error {
	if !facades.Schema().HasTable("tenant_course_schedules") {
		return facades.Schema().Create("tenant_course_schedules", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.UnsignedBigInteger("educational_stage_id")
			table.UnsignedBigInteger("course_id")
			table.String("day_of_week")           // saturday, sunday, monday, ...
			table.String("start_time").Nullable() // HH:MM format
			table.String("end_time").Nullable()   // HH:MM format
			table.String("instructor_name").Nullable()
			table.String("location").Nullable() // online, center name, etc.
			table.Integer("order_index").Default(0)
			table.String("status").Default("active") // active, hidden
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302144008CreateTenantCourseSchedulesTable) Down() error {
	return facades.Schema().DropIfExists("tenant_course_schedules")
}
