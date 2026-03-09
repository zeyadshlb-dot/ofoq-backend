package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302170100CreateAiWalletsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302170100CreateAiWalletsTable) Signature() string {
	return "20260302170100_create_ai_wallets_table"
}

// Up Run the migrations.
func (r *M20260302170100CreateAiWalletsTable) Up() error {
	if !facades.Schema().HasTable("ai_wallets") {
		return facades.Schema().Create("ai_wallets", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.Unique("tenant_id")
			table.Decimal("balance").Default(0)        // رصيد النقاط الحالي
			table.Decimal("total_consumed").Default(0) // إجمالي ما تم استهلاكه
			table.TimestampsTz()
		})
	}
	return nil
}

// Down Reverse the migrations.
func (r *M20260302170100CreateAiWalletsTable) Down() error {
	return facades.Schema().DropIfExists("ai_wallets")
}
