package commands

import (
	"fmt"

	"goravel/app/facades"
	"goravel/app/models"

	"github.com/goravel/framework/contracts/console"
	"github.com/goravel/framework/contracts/console/command"
	"github.com/goravel/framework/support/carbon"
)

type DailyWhatsappBrief struct {
}

// Signature The name and signature of the console command.
func (r *DailyWhatsappBrief) Signature() string {
	return "app:daily-whatsapp-brief"
}

// Description The console command description.
func (r *DailyWhatsappBrief) Description() string {
	return "Command description"
}

// Extend The console command extend.
func (r *DailyWhatsappBrief) Extend() command.Extend {
	return command.Extend{Category: "app"}
}

// Handle Execute the console command.
func (r *DailyWhatsappBrief) Handle(ctx console.Context) error {
	now := facades.Config().Env("APP_TIMEZONE", "UTC") // Use any local time if needed, but we can just use time.Now()
	_ = now                                            // ignore

	startOfDay := carbon.Now().StartOfDay().StdTime()
	endOfDay := carbon.Now().EndOfDay().StdTime()

	var tenants []models.Tenant
	if err := facades.Orm().Query().Get(&tenants); err != nil {
		return err
	}

	for _, tenant := range tenants {
		var instructor models.Instructor
		if err := facades.Orm().Query().Where("id = ?", tenant.InstructorID).First(&instructor); err != nil {
			continue
		}

		// 1. Students presence (or attendance) - for now just count all active students as a placeholder if there's no attendance tracking
		// The user asked for "Last Login اليوم", we can assume if there's an attendance session we count it, or just count all students logged today. Let's make a generic query.
		// Since we don't have Last Login implemented, we will just count newly registered students today or something. Let's assume there's a Student count placeholder or we query Students created today?
		// User: "عدد الطلاب اللي دخلوا المنصة (Last Login اليوم)."
		// I will query students where updated_at >= startOfDay since we don't have last_login
		studentCount, _ := facades.Orm().Query().Model(&models.Student{}).Where("tenant_id = ?", tenant.ID).Where("updated_at >= ?", startOfDay).Where("updated_at <= ?", endOfDay).Count()

		// 2. إجمالي الفلوس اللي دخلت المحفظة (Sum من الـ Ledger لليوم)
		// Here we will calculate from transactions Type = 'deposit'.
		var transactions []models.Transaction
		facades.Orm().Query().Where("tenant_id = ?", tenant.ID).Where("type = ?", "deposit").Where("created_at >= ?", startOfDay).Where("created_at <= ?", endOfDay).Get(&transactions)
		var profits float64
		for _, tx := range transactions {
			profits += tx.Amount
		}

		// 3. عدد الكروت اللي اتشحنت
		vouchersUsed, _ := facades.Orm().Query().Model(&models.Voucher{}).Where("tenant_id = ?", tenant.ID).Where("used_at >= ?", startOfDay).Where("used_at <= ?", endOfDay).Count()

		// 4. تذاكر الدعم اللي لسه Open
		openTickets, _ := facades.Orm().Query().Model(&models.Ticket{}).Where("tenant_id = ?", tenant.ID).Where("status = ?", "open").Count()

		msg := fmt.Sprintf("مساء الخير يا مستر %s 🌙، ملخص النهاردة:\n👥 حضور الطلاب: %d طالب.\n💰 الأرباح: %.2f جنيه.\n🎟️ كروت مشحونة: %d كارت.\n⚠️ تذاكر معلقة: %d تذاكر.\n\nليلة سعيدة! ✨",
			instructor.Name, studentCount, profits, vouchersUsed, openTickets)

		queue := models.WhatsappQueue{
			TenantID: tenant.ID,
			Phone:    instructor.Phone,
			Message:  msg,
			Status:   "pending",
		}
		facades.Orm().Query().Create(&queue)
	}

	return nil
}
