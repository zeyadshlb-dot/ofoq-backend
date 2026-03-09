package bootstrap

import (
	"github.com/goravel/framework/contracts/database/schema"

	"goravel/database/migrations"
)

func Migrations() []schema.Migration {
	return []schema.Migration{
		&migrations.M20210101000001CreateJobsTable{},
		&migrations.M20260228014011CreateSuperAdminsTable{},
		&migrations.M20260228014023CreateSystemConfigsTable{},
		&migrations.M20260228014038CreateAuditLogsTable{},
		&migrations.M20260228014054CreateSystemVersionsTable{},
		&migrations.M20260228015921CreateInstructorsTable{},
		&migrations.M20260228015931CreateInstructorWalletsTable{},
		&migrations.M20260228015943CreateTenantsTable{},
		&migrations.M20260228015952CreateTenantTeachersTable{},
		&migrations.M20260228020518CreateTenantFinancialAgreementsTable{},
		&migrations.M20260228021228CreateEducationalStagesTable{},
		&migrations.M20260228021849CreateStudentsTable{},
		&migrations.M20260228022942CreateStudentDevicesTable{},
		&migrations.M20260228022948AddMaxDevicesToTenantsTable{},
		&migrations.M20260228023322CreateWhatsappInstancesTable{},
		&migrations.M20260228023921CreateVoucherBatchesTable{},
		&migrations.M20260228023930CreateVouchersTable{},
		&migrations.M20260228023939CreatePayoutRequestsTable{},
		&migrations.M20260228023952AddFrozenBalanceToInstructorWalletsTable{},
		&migrations.M20260228025153AddBalanceToStudentsTable{},
		&migrations.M20260228025806CreatePromotersTable{},
		&migrations.M20260228025817AddPromoterIdToVouchersTable{},
		&migrations.M20260228025826CreateTicketsTable{},
		&migrations.M20260228025834CreateTicketRepliesTable{},
		&migrations.M20260228025843CreateCentersTable{},
		&migrations.M20260228025854CreateAttendanceSessionsTable{},
		&migrations.M20260228025907CreateOfflineAttendanceTable{},
		&migrations.M20260228025919CreateNotificationsTable{},
		&migrations.M20260228025927CreateTransactionsTable{},
		&migrations.M20260228025936CreateWhatsappCampaignsTable{},
		&migrations.M20260228025946CreateWhatsappQueueTable{},
		&migrations.M20260228033014CreateTenantAutomationSettingsTable{},
		// --- Course System ---
		&migrations.M20260302144000CreateTenantCoursesTable{},
		&migrations.M20260302144001CreateTenantCourseChaptersTable{},
		&migrations.M20260302144002CreateTenantCourseLessonsTable{},
		&migrations.M20260302144003CreateTenantExamsTable{},
		&migrations.M20260302144004CreateTenantExamQuestionsTable{},
		&migrations.M20260302144005CreateTenantExamAttemptsTable{},
		&migrations.M20260302144006CreateTenantExamAnswersTable{},
		&migrations.M20260302144007CreateTenantCourseEnrollmentsTable{},
		&migrations.M20260302144008CreateTenantCourseSchedulesTable{},
		&migrations.M20260302144009CreateTenantLessonProgressTable{},
		// --- Video System ---
		&migrations.M20260302145500CreateTenantVideosTable{},
		// --- AI Wallet System ---
		&migrations.M20260302170100CreateAiWalletsTable{},
		&migrations.M20260302170101CreateAiPointPackagesTable{},
		&migrations.M20260302170102CreateAiTransactionsTable{},
		// --- Live Sessions System ---
		&migrations.M20260302221500CreateLivePricingPackagesTable{},
		&migrations.M20260302221501CreateLiveWalletsTable{},
		&migrations.M20260302221502CreateLiveLedgersTable{},
		&migrations.M20260302221503AddLiveSessionIdToTenantCourseLessonsTable{},
		&migrations.M20260307221000AddEnrolledCourseIdsToStudentsTable{},
		&migrations.M20260309204828AddPointsToStudents{},
		// --- Attendance System ---
		&migrations.M20260309210000AddColumnsToAttendanceTables{},
	}
}
