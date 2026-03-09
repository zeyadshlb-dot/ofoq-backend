package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228023322CreateWhatsappInstancesTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228023322CreateWhatsappInstancesTable) Signature() string {
	return "20260228023322_create_whatsapp_instances_table"
}

// Up Run the migrations.
func (r *M20260228023322CreateWhatsappInstancesTable) Up() error {
	if !facades.Schema().HasTable("whatsapp_instances") {
		return facades.Schema().Create("whatsapp_instances", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.String("instance_name")
			table.String("instance_token")
			table.String("connected_phone").Nullable()
			table.String("status").Default("unpaired") // unpaired, connecting, connected, disconnected
			table.String("profile_picture").Nullable()
			table.TimestampsTz()

			table.Unique("tenant_id")
			table.Unique("instance_name")
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228023322CreateWhatsappInstancesTable) Down() error {
	return facades.Schema().DropIfExists("whatsapp_instances")
}
