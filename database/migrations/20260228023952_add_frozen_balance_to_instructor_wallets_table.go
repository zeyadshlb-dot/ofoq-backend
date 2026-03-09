package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228023952AddFrozenBalanceToInstructorWalletsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228023952AddFrozenBalanceToInstructorWalletsTable) Signature() string {
	return "20260228023952_add_frozen_balance_to_instructor_wallets_table"
}

// Up Run the migrations.
func (r *M20260228023952AddFrozenBalanceToInstructorWalletsTable) Up() error {
	return facades.Schema().Table("instructor_wallets", func(table schema.Blueprint) {
		table.Decimal("frozen_balance").Default(0)
	})
}

// Down Reverse the migrations.
func (r *M20260228023952AddFrozenBalanceToInstructorWalletsTable) Down() error {
	return nil
}
