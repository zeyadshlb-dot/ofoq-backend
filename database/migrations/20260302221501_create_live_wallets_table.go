package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302221501CreateLiveWalletsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302221501CreateLiveWalletsTable) Signature() string {
	return "20260302221501_create_live_wallets_table"
}

// Up Run the migrations.
func (r *M20260302221501CreateLiveWalletsTable) Up() error {
	if !facades.Schema().HasTable("live_wallets") {
		return facades.Schema().Create("live_wallets", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.Integer("balance_minutes").Default(0)
			table.Integer("current_capacity_limit").Default(0)
			table.TimestampsTz()
			table.SoftDeletes()

			// Optional foreign key to tenants if it exists
			// table.Foreign("tenant_id").References("id").On("tenants").OnDelete("cascade")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302221501CreateLiveWalletsTable) Down() error {
	return facades.Schema().DropIfExists("live_wallets")
}
