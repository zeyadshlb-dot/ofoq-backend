package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228015952CreateTenantTeachersTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228015952CreateTenantTeachersTable) Signature() string {
	return "20260228015952_create_tenant_teachers_table"
}

// Up Run the migrations.
func (r *M20260228015952CreateTenantTeachersTable) Up() error {
	if !facades.Schema().HasTable("tenant_teachers") {
		return facades.Schema().Create("tenant_teachers", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.String("name")
			table.String("phone")
			table.String("password")
			table.String("subject").Nullable()
			table.Decimal("revenue_share_percentage").Default(0)
			table.String("status").Default("active")
			table.Json("permissions").Nullable()
			table.TimestampsTz()
			table.SoftDeletes()

			table.Unique("phone")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228015952CreateTenantTeachersTable) Down() error {
	return facades.Schema().DropIfExists("tenant_teachers")
}
