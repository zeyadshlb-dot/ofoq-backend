package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228025919CreateNotificationsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228025919CreateNotificationsTable) Signature() string {
	return "20260228025919_create_notifications_table"
}

// Up Run the migrations.
func (r *M20260228025919CreateNotificationsTable) Up() error {
	if !facades.Schema().HasTable("notifications") {
		return facades.Schema().Create("notifications", func(table schema.Blueprint) {
			table.ID()
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228025919CreateNotificationsTable) Down() error {
	return facades.Schema().DropIfExists("notifications")
}
