package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302144004CreateTenantExamQuestionsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302144004CreateTenantExamQuestionsTable) Signature() string {
	return "20260302144004_create_tenant_exam_questions_table"
}

// Up Run the migrations.
func (r *M20260302144004CreateTenantExamQuestionsTable) Up() error {
	if !facades.Schema().HasTable("tenant_exam_questions") {
		return facades.Schema().Create("tenant_exam_questions", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("exam_id")
			// Question type: mcq, true_false, short_answer, ordering, matching, fill_blank
			table.String("type")
			table.Text("question_text")
			table.String("question_image").Nullable()
			// JSON: options for MCQ/matching/ordering
			// MCQ: [{"id":"a","text":"Option A","is_correct":true}, ...]
			// TrueFalse: stored as MCQ with 2 options
			// Ordering: [{"id":"1","text":"Step 1","correct_position":1}, ...]
			// Matching: [{"left":"Capital of Egypt","right":"Cairo"}, ...]
			// FillBlank: question_text contains {{blank}} placeholders
			table.Text("options_json").Nullable()
			// For short_answer and fill_blank
			table.Text("correct_answer").Nullable()
			table.Decimal("points").Default(1)
			table.Text("explanation").Nullable() // shown after answering
			table.Integer("order_index").Default(0)
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302144004CreateTenantExamQuestionsTable) Down() error {
	return facades.Schema().DropIfExists("tenant_exam_questions")
}
