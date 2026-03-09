package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228025834CreateTicketRepliesTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228025834CreateTicketRepliesTable) Signature() string {
	return "20260228025834_create_ticket_replies_table"
}

// Up Run the migrations.
func (r *M20260228025834CreateTicketRepliesTable) Up() error {
	if !facades.Schema().HasTable("ticket_replies") {
		return facades.Schema().Create("ticket_replies", func(table schema.Blueprint) {
			table.ID()
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228025834CreateTicketRepliesTable) Down() error {
	return facades.Schema().DropIfExists("ticket_replies")
}
