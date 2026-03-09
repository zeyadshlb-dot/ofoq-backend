package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228023930CreateVouchersTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228023930CreateVouchersTable) Signature() string {
	return "20260228023930_create_vouchers_table"
}

// Up Run the migrations.
func (r *M20260228023930CreateVouchersTable) Up() error {
	if !facades.Schema().HasTable("vouchers") {
		return facades.Schema().Create("vouchers", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.UnsignedBigInteger("batch_id")
			table.String("code")
			table.String("status").Default("active") // active, used, expired
			table.UnsignedBigInteger("used_by_student_id").Nullable()
			table.TimestampTz("used_at").Nullable()
			table.TimestampsTz()

			table.Unique("code")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228023930CreateVouchersTable) Down() error {
	return facades.Schema().DropIfExists("vouchers")
}
