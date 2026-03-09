package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228025946CreateWhatsappQueueTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228025946CreateWhatsappQueueTable) Signature() string {
	return "20260228025946_create_whatsapp_queue_table"
}

// Up Run the migrations.
func (r *M20260228025946CreateWhatsappQueueTable) Up() error {
	if !facades.Schema().HasTable("whatsapp_queue") {
		return facades.Schema().Create("whatsapp_queue", func(table schema.Blueprint) {
			table.ID()
			table.BigInteger("tenant_id").Unsigned()
			table.String("phone")
			table.Text("message")
			table.String("status").Default("pending")
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228025946CreateWhatsappQueueTable) Down() error {
	return facades.Schema().DropIfExists("whatsapp_queue")
}
