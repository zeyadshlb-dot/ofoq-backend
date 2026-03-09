package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228025907CreateOfflineAttendanceTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228025907CreateOfflineAttendanceTable) Signature() string {
	return "20260228025907_create_offline_attendance_table"
}

// Up Run the migrations.
func (r *M20260228025907CreateOfflineAttendanceTable) Up() error {
	if !facades.Schema().HasTable("offline_attendance") {
		return facades.Schema().Create("offline_attendance", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("attendance_session_id")
			table.UnsignedBigInteger("student_id")
			table.String("status") // present, absent, etc
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228025907CreateOfflineAttendanceTable) Down() error {
	return facades.Schema().DropIfExists("offline_attendance")
}
