package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228021849CreateStudentsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228021849CreateStudentsTable) Signature() string {
	return "20260228021849_create_students_table"
}

// Up Run the migrations.
func (r *M20260228021849CreateStudentsTable) Up() error {
	if !facades.Schema().HasTable("students") {
		return facades.Schema().Create("students", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.UnsignedBigInteger("educational_stage_id")
			table.String("name")
			table.String("phone")
			table.String("password")
			table.Json("custom_data").Nullable()
			table.String("status").Default("active")
			table.TimestampsTz()
			table.SoftDeletes()

			table.Unique("tenant_id", "phone")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228021849CreateStudentsTable) Down() error {
	return facades.Schema().DropIfExists("students")
}
