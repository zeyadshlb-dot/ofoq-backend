package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228020518CreateTenantFinancialAgreementsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228020518CreateTenantFinancialAgreementsTable) Signature() string {
	return "20260228020518_create_tenant_financial_agreements_table"
}

// Up Run the migrations.
func (r *M20260228020518CreateTenantFinancialAgreementsTable) Up() error {
	if !facades.Schema().HasTable("tenant_financial_agreements") {
		return facades.Schema().Create("tenant_financial_agreements", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.Decimal("free_storage_gb").Default(5)
			table.Decimal("ofoq_commission_percentage").Default(0)
			table.Decimal("custom_gb_price").Nullable()
			table.TimestampsTz()
			table.SoftDeletes()

			table.Unique("tenant_id")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228020518CreateTenantFinancialAgreementsTable) Down() error {
	return facades.Schema().DropIfExists("tenant_financial_agreements")
}
