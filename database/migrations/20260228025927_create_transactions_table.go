package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228025927CreateTransactionsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228025927CreateTransactionsTable) Signature() string {
	return "20260228025927_create_transactions_table"
}

// Up Run the migrations.
func (r *M20260228025927CreateTransactionsTable) Up() error {
	if !facades.Schema().HasTable("transactions") {
		return facades.Schema().Create("transactions", func(table schema.Blueprint) {
			table.ID()
			table.BigInteger("tenant_id").Unsigned()
			table.Double("amount")
			table.String("type")
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228025927CreateTransactionsTable) Down() error {
	return facades.Schema().DropIfExists("transactions")
}
