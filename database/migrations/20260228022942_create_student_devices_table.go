package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228022942CreateStudentDevicesTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228022942CreateStudentDevicesTable) Signature() string {
	return "20260228022942_create_student_devices_table"
}

// Up Run the migrations.
func (r *M20260228022942CreateStudentDevicesTable) Up() error {
	if !facades.Schema().HasTable("student_devices") {
		return facades.Schema().Create("student_devices", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.UnsignedBigInteger("student_id")
			table.String("device_fingerprint")
			table.String("device_name")
			table.String("device_type") // mobile, desktop, tablet
			table.TimestampTz("last_login_at").Nullable()
			table.TimestampsTz()

			table.Unique("student_id", "device_fingerprint")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228022942CreateStudentDevicesTable) Down() error {
	return facades.Schema().DropIfExists("student_devices")
}
