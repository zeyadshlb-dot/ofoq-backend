package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302144003CreateTenantExamsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302144003CreateTenantExamsTable) Signature() string {
	return "20260302144003_create_tenant_exams_table"
}

// Up Run the migrations.
func (r *M20260302144003CreateTenantExamsTable) Up() error {
	if !facades.Schema().HasTable("tenant_exams") {
		return facades.Schema().Create("tenant_exams", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.String("title")
			table.Text("description").Nullable()
			table.Integer("duration_minutes").Default(0) // 0 = no time limit
			table.Integer("max_attempts").Default(0)     // 0 = unlimited
			table.Decimal("passing_score").Default(60)   // percentage
			table.Boolean("shuffle_questions").Default(false)
			table.Boolean("shuffle_options").Default(false)
			table.Boolean("show_correct_answers").Default(true)
			table.Boolean("show_score_after_submit").Default(true)
			table.String("status").Default("active") // active, hidden, draft
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302144003CreateTenantExamsTable) Down() error {
	return facades.Schema().DropIfExists("tenant_exams")
}
