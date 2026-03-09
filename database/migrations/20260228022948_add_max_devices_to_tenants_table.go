package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228022948AddMaxDevicesToTenantsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228022948AddMaxDevicesToTenantsTable) Signature() string {
	return "20260228022948_add_max_devices_to_tenants_table"
}

// Up Run the migrations.
func (r *M20260228022948AddMaxDevicesToTenantsTable) Up() error {
	return facades.Schema().Table("tenants", func(table schema.Blueprint) {
		table.Integer("max_devices").Default(2)
	})
}

// Down Reverse the migrations.
func (r *M20260228022948AddMaxDevicesToTenantsTable) Down() error {
	return nil
}
