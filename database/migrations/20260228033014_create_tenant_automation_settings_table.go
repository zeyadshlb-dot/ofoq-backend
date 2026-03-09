package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228033014CreateTenantAutomationSettingsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228033014CreateTenantAutomationSettingsTable) Signature() string {
	return "20260228033014_create_tenant_automation_settings_table"
}

// Up Run the migrations.
func (r *M20260228033014CreateTenantAutomationSettingsTable) Up() error {
	if !facades.Schema().HasTable("tenant_automation_settings") {
		return facades.Schema().Create("tenant_automation_settings", func(table schema.Blueprint) {
			table.ID()
			table.BigInteger("tenant_id").Unsigned()
			table.String("event_name")
			table.Boolean("is_active").Default(false)
			table.Text("message_template")
			table.TimestampsTz()

			// Adding a foreign key referencing the tenants table
			// table.Foreign("tenant_id").References("id").On("tenants")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228033014CreateTenantAutomationSettingsTable) Down() error {
	return facades.Schema().DropIfExists("tenant_automation_settings")
}
