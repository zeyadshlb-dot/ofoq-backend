package migrations

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/app/facades"
)

type M20260302221503AddLiveSessionIdToTenantCourseLessonsTable struct{}

// Signature The unique signature for the migration.
func (r *M20260302221503AddLiveSessionIdToTenantCourseLessonsTable) Signature() string {
	return "20260302221503_add_live_session_id_to_tenant_course_lessons_table"
}

// Up Run the migrations.
func (r *M20260302221503AddLiveSessionIdToTenantCourseLessonsTable) Up() error {
	if facades.Schema().HasTable("tenant_course_lessons") && !facades.Schema().HasColumn("tenant_course_lessons", "live_session_id") {
		err := facades.Schema().Table("tenant_course_lessons", func(table schema.Blueprint) {
			table.String("live_session_id").Nullable()
		})
		if err != nil {
			return err
		}
	}

	if facades.Schema().HasTable("course_lessons") && !facades.Schema().HasColumn("course_lessons", "live_session_id") {
		err := facades.Schema().Table("course_lessons", func(table schema.Blueprint) {
			table.String("live_session_id").Nullable()
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// Down Reverse the migrations.
func (r *M20260302221503AddLiveSessionIdToTenantCourseLessonsTable) Down() error {
	if facades.Schema().HasTable("tenant_course_lessons") {
		err := facades.Schema().Table("tenant_course_lessons", func(table schema.Blueprint) {
			table.DropColumn("live_session_id")
		})
		if err != nil {
			return err
		}
	}

	if facades.Schema().HasTable("course_lessons") {
		err := facades.Schema().Table("course_lessons", func(table schema.Blueprint) {
			table.DropColumn("live_session_id")
		})
		if err != nil {
			return err
		}
	}

	return nil
}
