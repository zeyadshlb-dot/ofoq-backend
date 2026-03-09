package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260309210000AddColumnsToAttendanceTables struct{}

// Signature The unique signature for the migration.
func (r *M20260309210000AddColumnsToAttendanceTables) Signature() string {
	return "20260309210000_add_columns_to_attendance_tables"
}

// Up Run the migrations.
func (r *M20260309210000AddColumnsToAttendanceTables) Up() error {
	// Add columns to attendance_sessions if they don't exist
	if facades.Schema().HasTable("attendance_sessions") {
		if !facades.Schema().HasColumn("attendance_sessions", "tenant_id") {
			if err := facades.Schema().Table("attendance_sessions", func(table schema.Blueprint) {
				table.UnsignedBigInteger("tenant_id").Default(0)
			}); err != nil {
				return err
			}
		}
		if !facades.Schema().HasColumn("attendance_sessions", "name") {
			if err := facades.Schema().Table("attendance_sessions", func(table schema.Blueprint) {
				table.String("name").Default("")
			}); err != nil {
				return err
			}
		}
		if !facades.Schema().HasColumn("attendance_sessions", "date") {
			if err := facades.Schema().Table("attendance_sessions", func(table schema.Blueprint) {
				table.DateTime("date").Nullable()
			}); err != nil {
				return err
			}
		}
	}

	// Add columns to offline_attendance if they don't exist
	if facades.Schema().HasTable("offline_attendance") {
		if !facades.Schema().HasColumn("offline_attendance", "attendance_session_id") {
			if err := facades.Schema().Table("offline_attendance", func(table schema.Blueprint) {
				table.UnsignedBigInteger("attendance_session_id").Default(0)
			}); err != nil {
				return err
			}
		}
		if !facades.Schema().HasColumn("offline_attendance", "student_id") {
			if err := facades.Schema().Table("offline_attendance", func(table schema.Blueprint) {
				table.UnsignedBigInteger("student_id").Default(0)
			}); err != nil {
				return err
			}
		}
		if !facades.Schema().HasColumn("offline_attendance", "status") {
			if err := facades.Schema().Table("offline_attendance", func(table schema.Blueprint) {
				table.String("status").Default("present")
			}); err != nil {
				return err
			}
		}
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260309210000AddColumnsToAttendanceTables) Down() error {
	return nil
}
