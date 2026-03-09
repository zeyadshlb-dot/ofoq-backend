package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228015931CreateInstructorWalletsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228015931CreateInstructorWalletsTable) Signature() string {
	return "20260228015931_create_instructor_wallets_table"
}

// Up Run the migrations.
func (r *M20260228015931CreateInstructorWalletsTable) Up() error {
	if !facades.Schema().HasTable("instructor_wallets") {
		return facades.Schema().Create("instructor_wallets", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("instructor_id")
			table.Decimal("balance").Default(0)
			table.Decimal("total_spent").Default(0)
			table.Timestamp("last_charged_at").Nullable()
			table.TimestampsTz()
			table.SoftDeletes()

			table.Unique("instructor_id")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228015931CreateInstructorWalletsTable) Down() error {
	return facades.Schema().DropIfExists("instructor_wallets")
}
