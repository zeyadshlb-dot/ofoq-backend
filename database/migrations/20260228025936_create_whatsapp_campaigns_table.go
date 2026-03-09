package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260228025936CreateWhatsappCampaignsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260228025936CreateWhatsappCampaignsTable) Signature() string {
	return "20260228025936_create_whatsapp_campaigns_table"
}

// Up Run the migrations.
func (r *M20260228025936CreateWhatsappCampaignsTable) Up() error {
	if !facades.Schema().HasTable("whatsapp_campaigns") {
		return facades.Schema().Create("whatsapp_campaigns", func(table schema.Blueprint) {
			table.ID()
			table.TimestampsTz()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260228025936CreateWhatsappCampaignsTable) Down() error {
	return facades.Schema().DropIfExists("whatsapp_campaigns")
}
