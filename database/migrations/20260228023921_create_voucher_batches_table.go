package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228023921CreateVoucherBatchesTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228023921CreateVoucherBatchesTable) Signature() string {
	return "20260228023921_create_voucher_batches_table"
}

// Up Run the migrations.
func (r *M20260228023921CreateVoucherBatchesTable) Up() error {
	if !facades.Schema().HasTable("voucher_batches") {
		return facades.Schema().Create("voucher_batches", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.String("batch_name")
			table.Integer("quantity")
			table.Decimal("value_per_voucher")
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228023921CreateVoucherBatchesTable) Down() error {
	return facades.Schema().DropIfExists("voucher_batches")
}
