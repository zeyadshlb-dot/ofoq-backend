package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302145500CreateTenantVideosTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302145500CreateTenantVideosTable) Signature() string {
	return "20260302145500_create_tenant_videos_table"
}

// Up Run the migrations.
func (r *M20260302145500CreateTenantVideosTable) Up() error {
	if !facades.Schema().HasTable("tenant_videos") {
		return facades.Schema().Create("tenant_videos", func(table schema.Blueprint) {
			table.ID()
			table.UnsignedBigInteger("tenant_id")
			table.String("video_id").Comment("UUID unique identifier")
			table.String("original_name")
			table.String("status").Default("pending") // pending, processing, ready, failed
			table.Integer("progress").Default(0)
			table.Integer("duration_seconds").Default(0)
			table.BigInteger("file_size_bytes").Default(0)
			table.String("video_url").Nullable()
			table.Text("error_message").Nullable()
			table.UnsignedBigInteger("lesson_id").Nullable().Comment("Link to course lesson")
			table.TimestampsTz()
			table.SoftDeletes()
		})
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302145500CreateTenantVideosTable) Down() error {
	return facades.Schema().DropIfExists("tenant_videos")
}
