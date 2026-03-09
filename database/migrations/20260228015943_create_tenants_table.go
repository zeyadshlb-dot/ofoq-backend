package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228015943CreateTenantsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228015943CreateTenantsTable) Signature() string {
	return "20260228015943_create_tenants_table"
}

// Up Run the migrations.
func (r *M20260228015943CreateTenantsTable) Up() error {
	if !facades.Schema().HasTable("tenants") {
		return facades.Schema().Create("tenants", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("instructor_id")
			table.String("name")
			table.String("slug")
			table.String("custom_domain").Nullable()
			table.String("platform_type").Default("solo")
			table.String("status").Default("active")
			table.TimestampsTz()
			table.SoftDeletes()

			table.Unique("slug")
			table.Unique("custom_domain")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228015943CreateTenantsTable) Down() error {
	return facades.Schema().DropIfExists("tenants")
}
