package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302144007CreateTenantCourseEnrollmentsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302144007CreateTenantCourseEnrollmentsTable) Signature() string {
	return "20260302144007_create_tenant_course_enrollments_table"
}

// Up Run the migrations.
func (r *M20260302144007CreateTenantCourseEnrollmentsTable) Up() error {
	if !facades.Schema().HasTable("tenant_course_enrollments") {
		return facades.Schema().Create("tenant_course_enrollments", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("course_id")
			table.UnsignedBigInteger("student_id")
			table.Decimal("amount_paid").Default(0)
			table.String("payment_method").Default("free") // free, wallet, manual
			table.String("status").Default("active")       // active, expired, refunded
			table.TimestampTz("enrolled_at")
			table.TimestampTz("expires_at").Nullable()
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302144007CreateTenantCourseEnrollmentsTable) Down() error {
	return facades.Schema().DropIfExists("tenant_course_enrollments")
}
