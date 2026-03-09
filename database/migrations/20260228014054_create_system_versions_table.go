package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228014054CreateSystemVersionsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228014054CreateSystemVersionsTable) Signature() string {
	return "20260228014054_create_system_versions_table"
}

// Up Run the migrations.
func (r *M20260228014054CreateSystemVersionsTable) Up() error {
	if !facades.Schema().HasTable("system_versions") {
		return facades.Schema().Create("system_versions", func(table schema.Blueprint) {
			table.ID()
			table.String("version_code")
			table.Json("release_notes").Nullable()
			table.Boolean("is_critical").Default(false)
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228014054CreateSystemVersionsTable) Down() error {
	return facades.Schema().DropIfExists("system_versions")
}
