package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302144006CreateTenantExamAnswersTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302144006CreateTenantExamAnswersTable) Signature() string {
	return "20260302144006_create_tenant_exam_answers_table"
}

// Up Run the migrations.
func (r *M20260302144006CreateTenantExamAnswersTable) Up() error {
	if !facades.Schema().HasTable("tenant_exam_answers") {
		return facades.Schema().Create("tenant_exam_answers", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("attempt_id")
			table.UnsignedBigInteger("question_id")
			table.Text("answer_text").Nullable() // for short_answer, fill_blank
			table.Text("answer_json").Nullable() // for mcq, ordering, matching
			table.Boolean("is_correct").Default(false)
			table.Decimal("points_earned").Default(0)
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302144006CreateTenantExamAnswersTable) Down() error {
	return facades.Schema().DropIfExists("tenant_exam_answers")
}
