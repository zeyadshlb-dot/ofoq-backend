package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228025843CreateCentersTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228025843CreateCentersTable) Signature() string {
	return "20260228025843_create_centers_table"
}

// Up Run the migrations.
func (r *M20260228025843CreateCentersTable) Up() error {
	if !facades.Schema().HasTable("centers") {
		return facades.Schema().Create("centers", func(table schema.Blueprint) {
			table.ID()
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228025843CreateCentersTable) Down() error {
	return facades.Schema().DropIfExists("centers")
}
