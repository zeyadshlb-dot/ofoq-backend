package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302170102CreateAiTransactionsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302170102CreateAiTransactionsTable) Signature() string {
	return "20260302170102_create_ai_transactions_table"
}

// Up Run the migrations.
func (r *M20260302170102CreateAiTransactionsTable) Up() error {
	if !facades.Schema().HasTable("ai_transactions") {
		return facades.Schema().Create("ai_transactions", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.Decimal("points_amount") // عدد النقاط
			table.String("type", 10)       // credit أو debit
			table.String("description")    // وصف العملية
			table.TimestampsTz()
		})
	}
	return nil
}

// Down Reverse the migrations.
func (r *M20260302170102CreateAiTransactionsTable) Down() error {
	return facades.Schema().DropIfExists("ai_transactions")
}
