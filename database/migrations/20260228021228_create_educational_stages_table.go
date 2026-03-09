package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228021228CreateEducationalStagesTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228021228CreateEducationalStagesTable) Signature() string {
	return "20260228021228_create_educational_stages_table"
}

// Up Run the migrations.
func (r *M20260228021228CreateEducationalStagesTable) Up() error {
	if !facades.Schema().HasTable("educational_stages") {
		return facades.Schema().Create("educational_stages", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.String("name")
			table.String("short_description").Nullable()
			table.String("image_path")
			table.Integer("order_index").Default(0)
			table.String("status").Default("active")
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228021228CreateEducationalStagesTable) Down() error {
	return facades.Schema().DropIfExists("educational_stages")
}
