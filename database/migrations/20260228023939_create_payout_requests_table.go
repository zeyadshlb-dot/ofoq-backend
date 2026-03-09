package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228023939CreatePayoutRequestsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228023939CreatePayoutRequestsTable) Signature() string {
	return "20260228023939_create_payout_requests_table"
}

// Up Run the migrations.
func (r *M20260228023939CreatePayoutRequestsTable) Up() error {
	if !facades.Schema().HasTable("payout_requests") {
		return facades.Schema().Create("payout_requests", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("instructor_id")
			table.Decimal("requested_amount")
			table.Json("payout_method")
			table.String("status").Default("pending") // pending, transferred, rejected
			table.Text("admin_notes").Nullable()
			table.TimestampTz("processed_at").Nullable()
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228023939CreatePayoutRequestsTable) Down() error {
	return facades.Schema().DropIfExists("payout_requests")
}
