package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228025826CreateTicketsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228025826CreateTicketsTable) Signature() string {
	return "20260228025826_create_tickets_table"
}

// Up Run the migrations.
func (r *M20260228025826CreateTicketsTable) Up() error {
	if !facades.Schema().HasTable("tickets") {
		return facades.Schema().Create("tickets", func(table schema.Blueprint) {
			table.ID()
			table.BigInteger("tenant_id").Unsigned()
			table.String("title")
			table.String("status").Default("open")
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228025826CreateTicketsTable) Down() error {
	return facades.Schema().DropIfExists("tickets")
}
