package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260309204828AddPointsToStudents struct{}

// Signature The unique signature for the migration.
func (r *M20260309204828AddPointsToStudents) Signature() string {
	return "20260309204828_add_points_to_students"
}

// Up Run the migrations.
func (r *M20260309204828AddPointsToStudents) Up() error {
	if facades.Schema().HasTable("students") {
		return facades.Schema().Table("students", func(table schema.Blueprint) {
			table.Integer("points").Default(0)
		})
	}
	return nil
}

// Down Reverse the migrations.
func (r *M20260309204828AddPointsToStudents) Down() error {
	if facades.Schema().HasTable("students") {
		return facades.Schema().Table("students", func(table schema.Blueprint) {
			table.DropColumn("points")
		})
	}
	return nil
}
