package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228014011CreateSuperAdminsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228014011CreateSuperAdminsTable) Signature() string {
	return "20260228014011_create_super_admins_table"
}

// Up Run the migrations.
func (r *M20260228014011CreateSuperAdminsTable) Up() error {
	if !facades.Schema().HasTable("super_admins") {
		return facades.Schema().Create("super_admins", func(table schema.Blueprint) {
			table.ID()
			table.String("phone")
			table.Unique("phone")
			table.String("password")
			table.String("name")
			table.String("role").Default("super_admin")
			table.Timestamp("last_login_at").Nullable()
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228014011CreateSuperAdminsTable) Down() error {
	return facades.Schema().DropIfExists("super_admins")
}
