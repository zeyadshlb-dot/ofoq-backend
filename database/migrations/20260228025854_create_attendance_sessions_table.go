package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228025854CreateAttendanceSessionsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228025854CreateAttendanceSessionsTable) Signature() string {
	return "20260228025854_create_attendance_sessions_table"
}

// Up Run the migrations.
func (r *M20260228025854CreateAttendanceSessionsTable) Up() error {
	if !facades.Schema().HasTable("attendance_sessions") {
		return facades.Schema().Create("attendance_sessions", func(table schema.Blueprint) {
			table.ID()
			table.String("tenant_id")
			table.String("name")
			table.DateTime("date").Nullable()
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228025854CreateAttendanceSessionsTable) Down() error {
	return facades.Schema().DropIfExists("attendance_sessions")
}
