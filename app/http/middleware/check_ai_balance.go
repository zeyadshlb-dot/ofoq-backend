package middleware

import (
	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/utils"

	"github.com/goravel/framework/contracts/http"
)

// CheckAiBalance يتحقق من أن رصيد نقاط الذكاء الاصطناعي كافٍ للعملية المطلوبة
// requiredPoints: عدد النقاط المطلوبة للعملية (مثلاً 3 نقاط)
func CheckAiBalance(requiredPoints float64) http.Middleware {
	return func(ctx http.Context) {
		// استخراج المدرس من التوكن
		var instructor models.Instructor
		if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
			ctx.Request().AbortWithStatus(http.StatusUnauthorized)
			return
		}

		// جلب tenant_id من الريكوست (query أو body)
		tenantID := ctx.Request().InputInt("tenant_id")
		if tenantID == 0 {
			tenantID = ctx.Request().QueryInt("tenant_id")
		}
		if tenantID == 0 {
			utils.Error(ctx, http.StatusBadRequest, "tenant_id مطلوب", nil)
			ctx.Request().AbortWithStatus(http.StatusBadRequest)
			return
		}

		// جلب محفظة الذكاء الاصطناعي
		var wallet models.AiWallet
		if err := facades.Orm().Query().Where("tenant_id = ?", tenantID).First(&wallet); err != nil || wallet.ID == 0 {
			ctx.Response().Json(http.StatusPaymentRequired, map[string]any{
				"success": false,
				"message": "رصيد الذكاء الاصطناعي غير كافٍ",
				"data": map[string]any{
					"current_balance": 0,
					"required_points": requiredPoints,
				},
			})
			ctx.Request().AbortWithStatus(http.StatusPaymentRequired)
			return
		}

		// التحقق من كفاية الرصيد
		if wallet.Balance < requiredPoints {
			ctx.Response().Json(http.StatusPaymentRequired, map[string]any{
				"success": false,
				"message": "رصيد الذكاء الاصطناعي غير كافٍ",
				"data": map[string]any{
					"current_balance": wallet.Balance,
					"required_points": requiredPoints,
				},
			})
			ctx.Request().AbortWithStatus(http.StatusPaymentRequired)
			return
		}

		// الرصيد كافي → نكمل
		ctx.Request().Next()
	}
}
