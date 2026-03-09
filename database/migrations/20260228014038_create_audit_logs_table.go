package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228014038CreateAuditLogsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228014038CreateAuditLogsTable) Signature() string {
	return "20260228014038_create_audit_logs_table"
}

// Up Run the migrations.
func (r *M20260228014038CreateAuditLogsTable) Up() error {
	if !facades.Schema().HasTable("audit_logs") {
		return facades.Schema().Create("audit_logs", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("admin_id")
			table.String("action")
			table.Json("old_value").Nullable()
			table.Json("new_value").Nullable()
			table.String("ip_address").Nullable()
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228014038CreateAuditLogsTable) Down() error {
	return facades.Schema().DropIfExists("audit_logs")
}
