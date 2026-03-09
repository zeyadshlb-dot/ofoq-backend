package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302144001CreateTenantCourseChaptersTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302144001CreateTenantCourseChaptersTable) Signature() string {
	return "20260302144001_create_tenant_course_chapters_table"
}

// Up Run the migrations.
func (r *M20260302144001CreateTenantCourseChaptersTable) Up() error {
	if !facades.Schema().HasTable("tenant_course_chapters") {
		return facades.Schema().Create("tenant_course_chapters", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("course_id")
			table.String("title")
			table.Text("description").Nullable()
			table.Integer("order_index").Default(0)
			table.String("status").Default("active") // active, hidden
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302144001CreateTenantCourseChaptersTable) Down() error {
	return facades.Schema().DropIfExists("tenant_course_chapters")
}
