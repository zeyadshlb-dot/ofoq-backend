package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302144000CreateTenantCoursesTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302144000CreateTenantCoursesTable) Signature() string {
	return "20260302144000_create_tenant_courses_table"
}

// Up Run the migrations.
func (r *M20260302144000CreateTenantCoursesTable) Up() error {
	if !facades.Schema().HasTable("tenant_courses") {
		return facades.Schema().Create("tenant_courses", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.UnsignedBigInteger("educational_stage_id")
			table.String("title")
			table.Text("description").Nullable()
			table.String("image_path").Nullable()
			table.String("external_link").Nullable()
			table.String("pricing_type").Default("free") // free, paid
			table.Decimal("price").Default(0)
			table.Decimal("discount_price").Default(0)
			table.Integer("order_index").Default(0)
			table.String("status").Default("active") // active, hidden, draft
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302144000CreateTenantCoursesTable) Down() error {
	return facades.Schema().DropIfExists("tenant_courses")
}
