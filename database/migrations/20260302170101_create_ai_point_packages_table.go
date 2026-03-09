package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302170101CreateAiPointPackagesTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302170101CreateAiPointPackagesTable) Signature() string {
	return "20260302170101_create_ai_point_packages_table"
}

// Up Run the migrations.
func (r *M20260302170101CreateAiPointPackagesTable) Up() error {
	if !facades.Schema().HasTable("ai_point_packages") {
		return facades.Schema().Create("ai_point_packages", func(table schema.Blueprint) {
			table.ID()
			table.String("name")                       // اسم الباقة
			table.Integer("points_count")              // عدد النقاط في الباقة
			table.UnsignedBigInteger("price_in_qirsh") // السعر بالقروش
			table.Boolean("is_active").Default(true)   // هل الباقة مفعلة
			table.TimestampsTz()
		})
	}
	return nil
}

// Down Reverse the migrations.
func (r *M20260302170101CreateAiPointPackagesTable) Down() error {
	return facades.Schema().DropIfExists("ai_point_packages")
}
