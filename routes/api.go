package routes

import (
	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/http/controllers"
	"goravel/app/http/middleware"
)

func Api() {
	// Goravel v1.14+ handles CORS via the core Gin engine automatically
	// using settings from "config/cors.go".
	// You may register other global middlewares for API routes here like:
	// facades.Route().GlobalMiddleware(middleware.Throttle(60, 1))

	// Controllers
	userController := controllers.NewUserController()
	authController := controllers.NewSuperAdminAuthController()
	configController := controllers.NewSystemConfigController()
	auditController := controllers.NewAuditLogController()
	versionController := controllers.NewSystemVersionController()
	errorController := controllers.NewSystemErrorController()
	instructorAuthController := controllers.NewInstructorAuthController()
	dashboardWsController := controllers.NewDashboardWsController()
	tenantController := controllers.NewTenantController()
	teacherController := controllers.NewTenantTeacherController()
	stageController := controllers.NewEducationalStageController()
	studentAuthController := controllers.NewStudentAuthController()
	studentController := controllers.NewStudentController()
	whatsappController := controllers.NewWhatsappController()
	whatsappWebhookController := controllers.NewWhatsappWebhookController()
	voucherController := controllers.NewVoucherController()
	payoutController := controllers.NewPayoutController()

	courseController := controllers.NewCourseController()
	examController := controllers.NewExamController()
	scheduleController := controllers.NewCourseScheduleController()
	superadminLivePackageController := controllers.NewSuperadminLivePackageController()
	tenantLiveController := controllers.NewTenantLiveController()
	liveEngineController := controllers.NewLiveEngineController()
	analyticsController := controllers.NewAnalyticsController()
	aiChatController := controllers.NewAiChatController()
	attendanceController := controllers.NewAttendanceController()
	assignmentController := controllers.NewAssignmentController()

	// V1 Route Group
	v1 := facades.Route().Prefix("api/v1")
	{
		// Test Route
		v1.Get("/ping", func(ctx http.Context) http.Response {
			return ctx.Response().Json(200, http.Json{"message": "pong"})
		})

		// --- Webhooks ---
		v1.Post("/webhooks/whatsapp", whatsappWebhookController.Handle)

		// --- Super Admin Auth ---
		v1.Post("/auth/register", authController.Register)
		v1.Post("/auth/login", authController.Login)
		v1.Middleware(middleware.Auth("super_admin")).Get("/auth/me", authController.Me)

		// --- Instructor Auth & Dashboard ---
		v1.Post("/instructor/register", instructorAuthController.Register)
		v1.Post("/instructor/login", instructorAuthController.Login)
		v1.Middleware(middleware.Auth("instructor")).Get("/instructor/me", instructorAuthController.Me)
		v1.Get("/instructor/ws", dashboardWsController.Connect)

		// --- Teacher Auth ---
		v1.Post("/teacher/login", teacherController.Login)

		// --- Student Auth ---
		v1.Post("/student/register", studentAuthController.Register)
		v1.Post("/student/login", studentAuthController.Login)
		v1.Middleware(middleware.Auth("student")).Get("/student/me", studentAuthController.Me)

		// --- Tenant Management ---
		v1.Middleware(middleware.Auth("instructor")).Get("/tenants", tenantController.Index)
		v1.Middleware(middleware.Auth("instructor")).Post("/tenants", tenantController.Store)
		v1.Get("/tenants/layout", tenantController.GetLayout)
		v1.Middleware(middleware.Auth("instructor")).Post("/tenants/layout", tenantController.StoreLayout)
		v1.Middleware(middleware.Auth("instructor")).Put("/tenants/layout", tenantController.UpdateLayout)
		v1.Middleware(middleware.Auth("instructor")).Get("/tenants/video-wallet-stats", tenantController.GetVideoWalletStats)
		v1.Middleware(middleware.Auth("instructor")).Post("/tenants/video-wallet/recharge", tenantController.RechargeVideoWallet)
		v1.Middleware(middleware.Auth("instructor")).Get("/tenants/financial-agreement", tenantController.GetFinancialAgreement)
		v1.Middleware(middleware.Auth("instructor")).Put("/tenants/financial-agreement", tenantController.UpdateFinancialAgreement)

		// --- Teacher Management ---
		v1.Middleware(middleware.Auth("instructor")).Get("/teachers", teacherController.Index)
		v1.Middleware(middleware.Auth("instructor")).Post("/teachers", teacherController.Store)

		// --- Educational Stages ---
		v1.Get("/stages", stageController.Index)
		v1.Middleware(middleware.Auth("instructor")).Post("/stages", stageController.Store)
		v1.Middleware(middleware.Auth("instructor")).Put("/stages/{id}", stageController.Update)
		v1.Middleware(middleware.Auth("instructor")).Delete("/stages/{id}", stageController.Destroy)

		// --- Student Management ---
		v1.Middleware(middleware.Auth("instructor")).Get("/students", studentController.Index)
		v1.Get("/students/leaderboard", studentController.Leaderboard)
		v1.Middleware(middleware.Auth("instructor")).Put("/students/{id}", studentController.Update)
		v1.Middleware(middleware.Auth("instructor")).Delete("/students/{id}", studentController.Destroy)
		v1.Middleware(middleware.Auth("instructor")).Get("/students/{id}/progress", studentController.GetProgress)
		v1.Middleware(middleware.Auth("instructor")).Get("/students/devices", studentController.ListDevices)
		v1.Middleware(middleware.Auth("instructor")).Delete("/students/devices/{id}", studentController.DeleteDevice)

		// --- Attendance Sessions & Scanning (Instructor) ---
		v1.Middleware(middleware.Auth("instructor")).Get("/attendance/sessions", attendanceController.GetSessions)
		v1.Middleware(middleware.Auth("instructor")).Post("/attendance/sessions", attendanceController.CreateSession)
		v1.Middleware(middleware.Auth("instructor")).Post("/attendance/sessions/scan", attendanceController.ScanQR)
		v1.Middleware(middleware.Auth("instructor")).Get("/attendance/sessions/{id}/records", attendanceController.GetRecords)
		v1.Middleware(middleware.Auth("student")).Get("/attendance/my-records", attendanceController.GetStudentRecords)

		// --- Assignments (Instructor) ---
		v1.Middleware(middleware.Auth("instructor")).Post("/assignments", assignmentController.Create)
		v1.Middleware(middleware.Auth("instructor")).Get("/assignments", assignmentController.Index)
		v1.Middleware(middleware.Auth("instructor")).Get("/assignments/{id}/submissions", assignmentController.GetSubmissions)
		v1.Middleware(middleware.Auth("instructor")).Post("/assignments/submissions/{id}/grade", assignmentController.Grade)
		v1.Middleware(middleware.Auth("instructor")).Post("/assignments/submissions/{id}/ai-feedback", assignmentController.GenerateAIFeedback)
		v1.Middleware(middleware.Auth("instructor")).Delete("/assignments/{id}", assignmentController.Delete)

		// --- Assignments (Student) ---
		v1.Middleware(middleware.Auth("student")).Get("/assignments/my", assignmentController.StudentAssignments)
		v1.Middleware(middleware.Auth("student")).Post("/assignments/submit", assignmentController.Submit)

		// --- WhatsApp Management ---
		v1.Middleware(middleware.Auth("instructor")).Get("/whatsapp/connect", whatsappController.Connect)
		v1.Middleware(middleware.Auth("instructor")).Get("/whatsapp/status", whatsappController.GetStatus)
		v1.Middleware(middleware.Auth("instructor")).Delete("/whatsapp/disconnect", whatsappController.Disconnect)

		// --- Vouchers & Scratch Cards ---
		v1.Middleware(middleware.Auth("instructor")).Post("/vouchers/batch", voucherController.Store)
		v1.Middleware(middleware.Auth("instructor")).Get("/vouchers/batches", voucherController.IndexBatches)
		v1.Middleware(middleware.Auth("instructor")).Get("/vouchers/batches/{id}/vouchers", voucherController.ShowBatchVouchers)
		v1.Middleware(middleware.Auth("student")).Post("/vouchers/charge", voucherController.Charge)

		// --- Payouts & Withdrawals ---
		v1.Middleware(middleware.Auth("instructor")).Post("/payouts/request", payoutController.RequestPayout)
		v1.Middleware(middleware.Auth("super_admin")).Get("/payouts", payoutController.Index)
		v1.Middleware(middleware.Auth("super_admin")).Post("/payouts/{id}/approve", payoutController.ApprovePayout)
		v1.Middleware(middleware.Auth("super_admin")).Post("/payouts/{id}/reject", payoutController.RejectPayout)

		// ─────────────────────────────────────────────
		// COURSES SYSTEM
		// ─────────────────────────────────────────────

		// --- Courses ---
		v1.Get("/courses", courseController.IndexCourses)
		v1.Get("/courses/{id}", courseController.ShowCourse)
		v1.Middleware(middleware.Auth("instructor")).Post("/courses", courseController.StoreCourse)
		v1.Middleware(middleware.Auth("instructor")).Put("/courses/{id}", courseController.UpdateCourse)
		v1.Middleware(middleware.Auth("instructor")).Delete("/courses/{id}", courseController.DestroyCourse)

		// --- Course Enrollment ---
		v1.Middleware(middleware.Auth("student")).Post("/courses/enroll", courseController.EnrollStudent)

		// --- Chapters ---
		v1.Middleware(middleware.Auth("instructor")).Post("/chapters", courseController.StoreChapter)
		v1.Middleware(middleware.Auth("instructor")).Put("/chapters/{id}", courseController.UpdateChapter)
		v1.Middleware(middleware.Auth("instructor")).Delete("/chapters/{id}", courseController.DestroyChapter)
		v1.Middleware(middleware.Auth("instructor")).Post("/chapters/reorder", courseController.ReorderChapters)

		// --- Lessons ---
		v1.Middleware(middleware.Auth("instructor")).Post("/lessons", courseController.StoreLesson)
		v1.Middleware(middleware.Auth("instructor")).Put("/lessons/{id}", courseController.UpdateLesson)
		v1.Middleware(middleware.Auth("instructor")).Delete("/lessons/{id}", courseController.DestroyLesson)
		v1.Middleware(middleware.Auth("instructor")).Post("/lessons/reorder", courseController.ReorderLessons)

		// --- Lesson Progress (Student) ---
		v1.Middleware(middleware.Auth("student")).Post("/lessons/progress", courseController.TrackProgress)
		v1.Middleware(middleware.Auth("student")).Get("/lessons/progress", courseController.MyProgress)

		// ─────────────────────────────────────────────
		// EXAMS SYSTEM
		// ─────────────────────────────────────────────

		// --- Exams CRUD (Instructor) ---
		v1.Get("/exams", examController.IndexExams)
		v1.Middleware(middleware.Auth("instructor")).Post("/exams", examController.StoreExam)

		// --- Exam Taking Flow (Student) --- MUST be before /exams/{id} routes!
		v1.Middleware(middleware.Auth("student")).Get("/exams/attempts", examController.MyAttempts)
		v1.Middleware(middleware.Auth("student")).Post("/exams/start", examController.StartExam)
		v1.Middleware(middleware.Auth("student")).Post("/exams/answer", examController.AnswerQuestion)
		v1.Middleware(middleware.Auth("student")).Post("/exams/submit", examController.SubmitExam)

		// --- Exam Results & Analytics (Instructor) ---
		v1.Middleware(middleware.Auth("instructor")).Get("/exams/{id}/results", examController.GetExamResults)

		// --- Dynamic exam routes (MUST come after static /exams/* routes) ---
		v1.Get("/exams/{id}", examController.ShowExam)
		v1.Middleware(middleware.Auth("instructor")).Put("/exams/{id}", examController.UpdateExam)
		v1.Middleware(middleware.Auth("instructor")).Delete("/exams/{id}", examController.DestroyExam)

		// --- Exam Questions (Instructor) ---
		v1.Middleware(middleware.Auth("instructor")).Post("/exam-questions", examController.StoreQuestion)
		v1.Middleware(middleware.Auth("instructor")).Put("/exam-questions/{id}", examController.UpdateQuestion)
		v1.Middleware(middleware.Auth("instructor")).Delete("/exam-questions/{id}", examController.DestroyQuestion)
		v1.Middleware(middleware.Auth("instructor")).Post("/exam-questions/bulk", examController.BulkStoreQuestions)
		v1.Middleware(middleware.Auth("instructor")).Post("/exam-questions/reorder", examController.ReorderQuestions)

		// --- Exam Attempt Details (Instructor) ---
		v1.Middleware(middleware.Auth("instructor")).Get("/exam-attempts/{id}", examController.GetStudentAttemptDetails)

		// ─────────────────────────────────────────────
		// COURSE SCHEDULES
		// ─────────────────────────────────────────────
		v1.Get("/schedules", scheduleController.GetSchedule)
		v1.Middleware(middleware.Auth("instructor")).Post("/schedules", scheduleController.StoreSchedule)
		v1.Middleware(middleware.Auth("instructor")).Put("/schedules/{id}", scheduleController.UpdateSchedule)
		v1.Middleware(middleware.Auth("instructor")).Delete("/schedules/{id}", scheduleController.DestroySchedule)
		v1.Middleware(middleware.Auth("instructor")).Post("/schedules/auto-generate", scheduleController.AutoGenerateSchedule)

		// ─────────────────────────────────────────────
		// VIDEO SYSTEM
		// ─────────────────────────────────────────────
		videoController := controllers.NewVideoController()
		v1.Middleware(middleware.Auth("instructor")).Post("/videos/upload", videoController.Upload)
		v1.Get("/videos/{video_id}/status", videoController.GetStatus)
		v1.Get("/videos", videoController.IndexVideos)
		v1.Middleware(middleware.Auth("instructor")).Delete("/videos/{video_id}", videoController.DestroyVideo)

		// System Config Routes (Protected)
		v1.Middleware(middleware.Auth("super_admin")).Get("/configs", configController.Index)
		v1.Middleware(middleware.Auth("super_admin")).Post("/configs", configController.Store)
		v1.Middleware(middleware.Auth("super_admin")).Put("/configs", configController.Update)

		// Audit Log Routes (Protected)
		v1.Middleware(middleware.Auth("super_admin")).Get("/audit-logs", auditController.Index)

		// System Version Routes
		v1.Get("/versions", versionController.Index)
		v1.Middleware(middleware.Auth("super_admin")).Post("/versions", versionController.Store)

		// System Error Routes (Protected)
		v1.Middleware(middleware.Auth("super_admin")).Get("/errors", errorController.Index)

		// User Routes
		v1.Get("/users", userController.Index)

		// ─────────────────────────────────────────────
		// AI WALLET SYSTEM
		// ─────────────────────────────────────────────
		aiController := controllers.NewAiWalletController()

		// Admin — إدارة باقات النقاط والمحافظ
		v1.Middleware(middleware.Auth("super_admin")).Post("/ai/packages", aiController.StorePackage)
		v1.Middleware(middleware.Auth("super_admin")).Put("/ai/packages/{id}", aiController.UpdatePackage)
		v1.Middleware(middleware.Auth("super_admin")).Delete("/ai/packages/{id}", aiController.DestroyPackage)
		v1.Middleware(middleware.Auth("super_admin")).Post("/ai/admin/add-points", aiController.AdminAddPoints)
		v1.Middleware(middleware.Auth("super_admin")).Post("/ai/admin/deduct-points", aiController.AdminDeductPoints)
		v1.Middleware(middleware.Auth("super_admin")).Get("/ai/admin/wallets", aiController.AdminListWallets)

		// Tenant — الرصيد والسجل والباقات
		v1.Middleware(middleware.Auth("instructor")).Get("/ai/packages", aiController.IndexPackages)
		v1.Middleware(middleware.Auth("instructor")).Get("/ai/balance", aiController.GetBalance)
		v1.Middleware(middleware.Auth("instructor")).Get("/ai/packages/available", aiController.ListAvailablePackages)
		v1.Middleware(middleware.Auth("instructor")).Post("/ai/purchase", aiController.PurchasePackage)

		// ─────────────────────────────────────────────
		// PAYMENT GATEWAY SYSTEM
		// ─────────────────────────────────────────────
		paymentController := controllers.NewPaymentController()

		// Admin — إدارة بوابات الدفع
		v1.Middleware(middleware.Auth("super_admin")).Get("/payments/gateways", paymentController.ListGateways)
		v1.Middleware(middleware.Auth("super_admin")).Post("/payments/gateways", paymentController.UpsertGateway)
		v1.Middleware(middleware.Auth("super_admin")).Delete("/payments/gateways/{gateway_id}", paymentController.DeleteGateway)

		// Tenant — إعداد بوابات المدرس
		v1.Middleware(middleware.Auth("instructor")).Get("/payments/gateways/available", paymentController.ListAvailableGateways)
		v1.Middleware(middleware.Auth("instructor")).Post("/payments/tenant-gateways", paymentController.ConfigureTenantGateway)
		v1.Middleware(middleware.Auth("instructor")).Get("/payments/tenant-gateways", paymentController.ListTenantGateways)

		// Student — بدء الدفع
		v1.Middleware(middleware.Auth("student")).Post("/payments/initiate", paymentController.InitiatePayment)

		// Webhook — استقبال تأكيدات الدفع (بدون Auth — البوابة بتبعت)
		v1.Post("/payments/webhook/{gateway_id}/{tenant_id}", paymentController.HandleWebhook)

		// ─────────────────────────────────────────────
		// LIVE SESSIONS SYSTEM
		// ─────────────────────────────────────────────
		// Super Admin
		v1.Middleware(middleware.Auth("super_admin")).Get("/live/packages", superadminLivePackageController.Index)
		v1.Middleware(middleware.Auth("super_admin")).Post("/live/packages", superadminLivePackageController.Store)
		v1.Middleware(middleware.Auth("super_admin")).Put("/live/packages", superadminLivePackageController.Update)
		v1.Middleware(middleware.Auth("super_admin")).Delete("/live/packages", superadminLivePackageController.Destroy)

		// Tenant (Instructor)
		v1.Middleware(middleware.Auth("instructor")).Get("/live/wallet", tenantLiveController.GetWallet)
		v1.Middleware(middleware.Auth("instructor")).Get("/live/ledger", tenantLiveController.GetLedger)
		v1.Middleware(middleware.Auth("instructor")).Get("/live/packages/available", tenantLiveController.ListAvailablePackages)
		v1.Middleware(middleware.Auth("instructor")).Post("/live/buy-package", tenantLiveController.BuyPackage)
		v1.Middleware(middleware.Auth("instructor")).Post("/live/store-session", tenantLiveController.StoreSession)
		v1.Middleware(middleware.Auth("instructor")).Get("/live/session-stats", tenantLiveController.GetSessionStats)
		v1.Middleware(middleware.Auth("instructor")).Post("/live/deduct-minutes", tenantLiveController.DeductSessionMinutes)

		// Engine (Core WebRTC & Session Lifecycle)
		v1.Middleware(middleware.Auth("instructor")).Post("/live/start", liveEngineController.Start)
		v1.Middleware(middleware.Auth("student")).Get("/live/join/{session_id}", liveEngineController.Join)
		v1.Middleware(middleware.Auth("instructor")).Post("/live/end", liveEngineController.End)

		// WebSockets Signaling
		v1.Get("/live/ws/{session_id}", liveEngineController.WsConnect)

		// Analytics
		v1.Middleware(middleware.Auth("instructor")).Get("/analytics/summary", analyticsController.GetDashboardSummary)
		v1.Middleware(middleware.Auth("instructor")).Get("/analytics/video", analyticsController.GetVideoAnalytics)
		v1.Middleware(middleware.Auth("instructor")).Get("/analytics/advanced-reports", analyticsController.GetAdvancedReports)

		// AI Chat
		v1.Middleware(middleware.Auth("instructor")).Post("/ai/chat", aiChatController.Chat)
	}
}
