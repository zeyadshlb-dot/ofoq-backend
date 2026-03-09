package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228025806CreatePromotersTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228025806CreatePromotersTable) Signature() string {
	return "20260228025806_create_promoters_table"
}

// Up Run the migrations.
func (r *M20260228025806CreatePromotersTable) Up() error {
	if !facades.Schema().HasTable("promoters") {
		return facades.Schema().Create("promoters", func(table schema.Blueprint) {
			table.ID()
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228025806CreatePromotersTable) Down() error {
	return facades.Schema().DropIfExists("promoters")
}
