package ai

import (
	"fmt"

	"github.com/goravel/framework/contracts/database/orm"

	"goravel/app/facades"
	"goravel/app/models"
)

// AiWalletService تدير عمليات الإيداع والخصم لنقاط الذكاء الاصطناعي
type AiWalletService struct{}

func NewAiWalletService() *AiWalletService {
	return &AiWalletService{}
}

// DeductPoints تخصم نقاط من محفظة الذكاء الاصطناعي وتسجل الحركة
// تستخدم DB Transaction لضمان عدم التلاعب
func (s *AiWalletService) DeductPoints(tenantID uint, points float64, description string) error {
	return facades.Orm().Transaction(func(tx orm.Query) error {
		// 1. جلب المحفظة مع قفل للتحديث
		var wallet models.AiWallet
		if err := tx.LockForUpdate().Where("tenant_id = ?", tenantID).First(&wallet); err != nil {
			return fmt.Errorf("المحفظة غير موجودة لهذه المنصة")
		}

		// 2. التحقق من كفاية الرصيد
		if wallet.Balance < points {
			return fmt.Errorf("رصيد الذكاء الاصطناعي غير كافٍ (المتاح: %.0f، المطلوب: %.0f)", wallet.Balance, points)
		}

		// 3. خصم النقاط وتحديث الإجمالي المستهلك
		wallet.Balance -= points
		wallet.TotalConsumed += points
		if err := tx.Save(&wallet); err != nil {
			return err
		}

		// 4. تسجيل الحركة في السجل (Ledger)
		transaction := models.AiTransaction{
			TenantID:     tenantID,
			PointsAmount: points,
			Type:         "debit",
			Description:  description,
		}
		if err := tx.Create(&transaction); err != nil {
			return err
		}

		return nil
	})
}

// AddPoints تضيف نقاط إلى محفظة الذكاء الاصطناعي وتسجل الحركة
// تُستدعى بعد الشراء الناجح لباقة نقاط
func (s *AiWalletService) AddPoints(tenantID uint, points float64, description string) error {
	return facades.Orm().Transaction(func(tx orm.Query) error {
		// 1. جلب أو إنشاء المحفظة
		var wallet models.AiWallet
		err := tx.LockForUpdate().Where("tenant_id = ?", tenantID).First(&wallet)
		if err != nil || wallet.ID == 0 {
			// إنشاء محفظة جديدة
			wallet = models.AiWallet{
				TenantID:      tenantID,
				Balance:       0,
				TotalConsumed: 0,
			}
			if err := tx.Create(&wallet); err != nil {
				return err
			}
		}

		// 2. إضافة النقاط
		wallet.Balance += points
		if err := tx.Save(&wallet); err != nil {
			return err
		}

		// 3. تسجيل الحركة في السجل (Ledger)
		transaction := models.AiTransaction{
			TenantID:     tenantID,
			PointsAmount: points,
			Type:         "credit",
			Description:  description,
		}
		if err := tx.Create(&transaction); err != nil {
			return err
		}

		return nil
	})
}

// GetBalance تُرجع الرصيد الحالي لمحفظة المنصة
func (s *AiWalletService) GetBalance(tenantID uint) (*models.AiWallet, error) {
	var wallet models.AiWallet
	if err := facades.Orm().Query().Where("tenant_id = ?", tenantID).First(&wallet); err != nil {
		return nil, fmt.Errorf("المحفظة غير موجودة")
	}
	return &wallet, nil
}

// GetLedger تُرجع سجل الحركات لمنصة محددة
func (s *AiWalletService) GetLedger(tenantID uint) ([]models.AiTransaction, error) {
	var transactions []models.AiTransaction
	if err := facades.Orm().Query().Where("tenant_id = ?", tenantID).Order("created_at desc").Find(&transactions); err != nil {
		return nil, err
	}
	return transactions, nil
}

// GetLedgerPaginated تُرجع سجل الحركات مع pagination
func (s *AiWalletService) GetLedgerPaginated(tenantID uint, page, perPage int) ([]models.AiTransaction, int64, error) {
	var transactions []models.AiTransaction

	// Count total
	total, _ := facades.Orm().Query().Model(&models.AiTransaction{}).Where("tenant_id = ?", tenantID).Count()

	// Paginate
	offset := (page - 1) * perPage
	if err := facades.Orm().Query().Where("tenant_id = ?", tenantID).Order("created_at desc").Offset(offset).Limit(perPage).Find(&transactions); err != nil {
		return nil, 0, err
	}

	return transactions, total, nil
}
