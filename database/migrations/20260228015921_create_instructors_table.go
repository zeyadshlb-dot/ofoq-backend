package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228015921CreateInstructorsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228015921CreateInstructorsTable) Signature() string {
	return "20260228015921_create_instructors_table"
}

// Up Run the migrations.
func (r *M20260228015921CreateInstructorsTable) Up() error {
	if !facades.Schema().HasTable("instructors") {
		return facades.Schema().Create("instructors", func(table schema.Blueprint) {
			table.ID()
			table.String("phone")
			table.String("password")
			table.String("name")
			table.String("email").Nullable()
			table.String("national_id")
			table.Text("bio").Nullable()
			table.Json("withdrawal_method").Nullable()
			table.String("status").Default("active")
			table.TimestampsTz()
			table.SoftDeletes()

			table.Unique("phone")
			table.Unique("national_id")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228015921CreateInstructorsTable) Down() error {
	return facades.Schema().DropIfExists("instructors")
}
