package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228025153AddBalanceToStudentsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228025153AddBalanceToStudentsTable) Signature() string {
	return "20260228025153_add_balance_to_students_table"
}

// Up Run the migrations.
func (r *M20260228025153AddBalanceToStudentsTable) Up() error {
	return facades.Schema().Table("students", func(table schema.Blueprint) {
		table.Decimal("balance").Default(0)
	})
}

// Down Reverse the migrations.
func (r *M20260228025153AddBalanceToStudentsTable) Down() error {
	return nil
}
