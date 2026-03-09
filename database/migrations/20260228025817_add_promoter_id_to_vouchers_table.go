package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228025817AddPromoterIdToVouchersTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228025817AddPromoterIdToVouchersTable) Signature() string {
	return "20260228025817_add_promoter_id_to_vouchers_table"
}

// Up Run the migrations.
func (r *M20260228025817AddPromoterIdToVouchersTable) Up() error {
	return facades.Schema().Table("vouchers", func(table schema.Blueprint) {

	})
}

// Down Reverse the migrations.
func (r *M20260228025817AddPromoterIdToVouchersTable) Down() error {
	return nil
}
