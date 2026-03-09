package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302221500CreateLivePricingPackagesTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302221500CreateLivePricingPackagesTable) Signature() string {
	return "20260302221500_create_live_pricing_packages_table"
}

// Up Run the migrations.
func (r *M20260302221500CreateLivePricingPackagesTable) Up() error {
	if !facades.Schema().HasTable("live_pricing_packages") {
		return facades.Schema().Create("live_pricing_packages", func(table schema.Blueprint) {
			table.ID()
			table.String("name_ar")
			table.Integer("price_qirsh")
			table.Integer("total_minutes")
			table.Integer("max_capacity")
			table.Boolean("is_active").Default(true)
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302221500CreateLivePricingPackagesTable) Down() error {
	return facades.Schema().DropIfExists("live_pricing_packages")
}
