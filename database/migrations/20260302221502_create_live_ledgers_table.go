package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302221502CreateLiveLedgersTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302221502CreateLiveLedgersTable) Signature() string {
	return "20260302221502_create_live_ledgers_table"
}

// Up Run the migrations.
func (r *M20260302221502CreateLiveLedgersTable) Up() error {
	if !facades.Schema().HasTable("live_ledgers") {
		return facades.Schema().Create("live_ledgers", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.String("transaction_type") // charge, deduct
			table.Integer("minutes")
			table.Integer("amount_qirsh").Default(0)
			table.String("reference_id").Nullable()
			table.TimestampsTz()
			table.SoftDeletes()

			// Optional foreign key to tenants if it exists
			// table.Foreign("tenant_id").References("id").On("tenants").OnDelete("cascade")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302221502CreateLiveLedgersTable) Down() error {
	return facades.Schema().DropIfExists("live_ledgers")
}
