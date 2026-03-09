package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228014023CreateSystemConfigsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228014023CreateSystemConfigsTable) Signature() string {
	return "20260228014023_create_system_configs_table"
}

// Up Run the migrations.
func (r *M20260228014023CreateSystemConfigsTable) Up() error {
	if !facades.Schema().HasTable("system_configs") {
		return facades.Schema().Create("system_configs", func(table schema.Blueprint) {
			table.ID()
			table.String("config_key")
			table.Unique("config_key")
			table.String("config_value")
			table.UnsignedBigInteger("updated_by").Nullable()
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228014023CreateSystemConfigsTable) Down() error {
	return facades.Schema().DropIfExists("system_configs")
}
