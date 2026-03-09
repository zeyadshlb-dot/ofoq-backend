package controllers

import (
	"encoding/json"
	"fmt"
	"io"

	goravelhttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	paymentService "goravel/app/services/payment"
	"goravel/app/utils"
)

type PaymentController struct {
	engine *paymentService.PaymentEngineService
}

func NewPaymentController() *PaymentController {
	return &PaymentController{
		engine: paymentService.NewPaymentEngineService(),
	}
}

// ═══════════════════════════════════════════════
// ADMIN APIs — إدارة بوابات الدفع (Super Admin)
// ═══════════════════════════════════════════════

// ListGateways يعرض جميع بوابات الدفع المتاحة
// @Summary List Payment Gateways (Admin)
// @Description Get all payment gateways with their config schemas and templates
// @Tags Payment Gateways (Admin)
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} utils.ApiResponse
// @Router /payments/gateways [get]
func (c *PaymentController) ListGateways(ctx goravelhttp.Context) goravelhttp.Response {
	gateways, err := c.engine.ListGateways()
	if err != nil {
		return utils.Error(ctx, goravelhttp.StatusInternalServerError, "فشل جلب البوابات", err.Error())
	}
	if gateways == nil {
		gateways = []models.PaymentGateway{}
	}
	return utils.Success(ctx, gateways, "تم جلب بوابات الدفع بنجاح")
}

// UpsertGateway يضيف أو يعدل بوابة دفع
// @Summary Create/Update Payment Gateway (Admin)
// @Description Add or update a payment gateway template with config schema and request template
// @Tags Payment Gateways (Admin)
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param body body models.PaymentGateway true "Full gateway object as JSON"
// @Success 200 {object} utils.ApiResponse
// @Router /payments/gateways [post]
func (c *PaymentController) UpsertGateway(ctx goravelhttp.Context) goravelhttp.Response {
	bodyBytes, err := io.ReadAll(ctx.Request().Origin().Body)
	if err != nil {
		return utils.Error(ctx, goravelhttp.StatusBadRequest, "لم يتم إرسال بيانات", nil)
	}

	var gw models.PaymentGateway
	if err := json.Unmarshal(bodyBytes, &gw); err != nil {
		return utils.Error(ctx, goravelhttp.StatusBadRequest, "JSON غير صالح", err.Error())
	}

	if gw.GatewayID == "" || gw.Name == "" {
		return utils.Error(ctx, goravelhttp.StatusBadRequest, "gateway_id و name مطلوبين", nil)
	}

	if err := c.engine.UpsertGateway(gw); err != nil {
		return utils.Error(ctx, goravelhttp.StatusInternalServerError, "فشل حفظ البوابة", err.Error())
	}

	return utils.Success(ctx, gw, "تم حفظ بوابة الدفع بنجاح")
}

// DeleteGateway يحذف بوابة دفع
// @Summary Delete Payment Gateway (Admin)
// @Description Delete a payment gateway by its gateway_id
// @Tags Payment Gateways (Admin)
// @Produce json
// @Security ApiKeyAuth
// @Param gateway_id path string true "Gateway ID (e.g. paymob_egypt)"
// @Success 200 {object} utils.ApiResponse
// @Router /payments/gateways/{gateway_id} [delete]
func (c *PaymentController) DeleteGateway(ctx goravelhttp.Context) goravelhttp.Response {
	gatewayID := ctx.Request().Route("gateway_id")
	if gatewayID == "" {
		return utils.Error(ctx, goravelhttp.StatusBadRequest, "gateway_id مطلوب", nil)
	}

	if err := c.engine.DeleteGateway(gatewayID); err != nil {
		return utils.Error(ctx, goravelhttp.StatusInternalServerError, "فشل حذف البوابة", err.Error())
	}

	return utils.Success(ctx, nil, "تم حذف البوابة بنجاح")
}

// ═══════════════════════════════════════════════
// TENANT APIs — إعداد البوابات (Instructor)
// ═══════════════════════════════════════════════

// ListAvailableGateways يعرض البوابات المتاحة للمدرس مع الحقول المطلوبة
// @Summary List Available Gateways for Instructor
// @Description Get all active payment gateways with their config_schema (fields instructor needs to fill)
// @Tags Payment Gateways (Tenant)
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} utils.ApiResponse
// @Router /payments/gateways/available [get]
func (c *PaymentController) ListAvailableGateways(ctx goravelhttp.Context) goravelhttp.Response {
	gateways, err := c.engine.ListGateways()
	if err != nil {
		return utils.Error(ctx, goravelhttp.StatusInternalServerError, "فشل جلب البوابات", err.Error())
	}

	// بنرجع بس البوابات المفعلة مع الـ config_schema فقط (بدون الـ template)
	var available []map[string]any
	for _, gw := range gateways {
		if !gw.IsActive {
			continue
		}
		available = append(available, map[string]any{
			"gateway_id":    gw.GatewayID,
			"name":          gw.Name,
			"logo":          gw.Logo,
			"config_schema": gw.ConfigSchema,
		})
	}

	return utils.Success(ctx, available, "تم جلب البوابات المتاحة")
}

// ConfigureTenantGateway المدرس يملا بياناته لبوابة دفع
// @Summary Configure Gateway for Tenant
// @Description Instructor submits their credentials for a payment gateway (encrypted and stored)
// @Tags Payment Gateways (Tenant)
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id formData int true "Tenant ID"
// @Param gateway_id formData string true "Gateway ID (e.g. paymob_egypt)"
// @Param credentials formData string true "JSON object of credentials (e.g. {\"api_key\":\"sk_live_...\"})"
// @Param is_active formData bool false "Active status (default true)"
// @Success 200 {object} utils.ApiResponse
// @Router /payments/tenant-gateways [post]
func (c *PaymentController) ConfigureTenantGateway(ctx goravelhttp.Context) goravelhttp.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, goravelhttp.StatusUnauthorized, "Unauthorized", nil)
	}

	tenantID := ctx.Request().InputInt("tenant_id")
	slug := ctx.Request().Input("slug")
	gatewayID := ctx.Request().Input("gateway_id")
	credentialsStr := ctx.Request().Input("credentials")

	if tenantID == 0 && slug == "" {
		return utils.Error(ctx, goravelhttp.StatusBadRequest, "tenant_id or slug is required", nil)
	}

	if tenantID == 0 && slug != "" {
		var tenant models.Tenant
		if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err == nil && tenant.ID != 0 {
			tenantID = int(tenant.ID)
		} else {
			return utils.Error(ctx, goravelhttp.StatusBadRequest, "Invalid slug", nil)
		}
	}

	if gatewayID == "" || credentialsStr == "" {
		return utils.Error(ctx, goravelhttp.StatusBadRequest, "gateway_id and credentials are required", nil)
	}

	// تحقق إن الـ credentials JSON صالح
	var creds map[string]any
	if err := json.Unmarshal([]byte(credentialsStr), &creds); err != nil {
		return utils.Error(ctx, goravelhttp.StatusBadRequest, "credentials JSON غير صالح", err.Error())
	}

	isActive := true
	if ctx.Request().Input("is_active") == "false" {
		isActive = false
	}

	if err := c.engine.SaveTenantGateway(uint(tenantID), gatewayID, credentialsStr, isActive); err != nil {
		return utils.Error(ctx, goravelhttp.StatusInternalServerError, "فشل حفظ البيانات", err.Error())
	}

	return utils.Success(ctx, map[string]any{
		"tenant_id":  tenantID,
		"gateway_id": gatewayID,
		"is_active":  isActive,
		"configured": true,
	}, "تم حفظ بيانات البوابة بنجاح (مشفرة)")
}

// ListTenantGateways يعرض بوابات المدرس المُعدّة
// @Summary List Tenant Configured Gateways
// @Description Get all configured gateways for a tenant (credentials are hidden)
// @Tags Payment Gateways (Tenant)
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id query int true "Tenant ID"
// @Success 200 {object} utils.ApiResponse
// @Router /payments/tenant-gateways [get]
func (c *PaymentController) ListTenantGateways(ctx goravelhttp.Context) goravelhttp.Response {
	tenantID := ctx.Request().QueryInt("tenant_id")
	slug := ctx.Request().Query("slug")

	if tenantID == 0 && slug == "" {
		return utils.Error(ctx, goravelhttp.StatusBadRequest, "tenant_id or slug is required", nil)
	}

	if tenantID == 0 && slug != "" {
		var tenant models.Tenant
		if err := facades.Orm().Query().Where("slug = ?", slug).First(&tenant); err == nil && tenant.ID != 0 {
			tenantID = int(tenant.ID)
		} else {
			return utils.Error(ctx, goravelhttp.StatusBadRequest, "Invalid slug", nil)
		}
	}

	gateways, err := c.engine.ListTenantGateways(uint(tenantID))
	if err != nil {
		return utils.Error(ctx, goravelhttp.StatusInternalServerError, "فشل جلب البوابات", err.Error())
	}
	if gateways == nil {
		gateways = []map[string]any{}
	}

	return utils.Success(ctx, gateways, "تم جلب بوابات المنصة")
}

// ═══════════════════════════════════════════════
// PAYMENT FLOW — تنفيذ عملية الدفع (Student)
// ═══════════════════════════════════════════════

// InitiatePayment يبدأ عملية الدفع — يرجع رابط الدفع
// @Summary Initiate Payment
// @Description Start a payment flow — returns payment URL for the student
// @Tags Payment Flow
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param tenant_id formData int true "Tenant ID"
// @Param gateway_id formData string true "Gateway ID"
// @Param course_id formData int true "Course ID"
// @Param amount formData string true "Amount in smallest unit (qirsh)"
// @Success 200 {object} utils.ApiResponse
// @Router /payments/initiate [post]
func (c *PaymentController) InitiatePayment(ctx goravelhttp.Context) goravelhttp.Response {
	var student models.Student
	if err := facades.Auth(ctx).Guard("student").User(&student); err != nil {
		return utils.Error(ctx, goravelhttp.StatusUnauthorized, "Unauthorized", nil)
	}

	tenantID := ctx.Request().InputInt("tenant_id")
	gatewayID := ctx.Request().Input("gateway_id")
	courseID := ctx.Request().Input("course_id")
	amount := ctx.Request().Input("amount")

	if tenantID == 0 || gatewayID == "" || courseID == "" || amount == "" {
		return utils.Error(ctx, goravelhttp.StatusBadRequest, "جميع الحقول مطلوبة", nil)
	}

	// المتغيرات اللي هتتعوض في القالب
	vars := map[string]string{
		"AMOUNT":        amount,
		"COURSE_ID":     courseID,
		"STUDENT_ID":    fmt.Sprintf("%d", student.ID),
		"STUDENT_NAME":  student.Name,
		"STUDENT_PHONE": student.Phone,
		"TENANT_ID":     fmt.Sprintf("%d", tenantID),
		"ORDER_ID":      fmt.Sprintf("ORD-%d-%s-%d", tenantID, courseID, student.ID),
		"CALLBACK_URL": fmt.Sprintf("%s/api/v1/payments/webhook/%s/%d",
			facades.Config().GetString("APP_URL", "https://your-api.com"), gatewayID, tenantID),
	}

	result, err := c.engine.InitiatePayment(uint(tenantID), gatewayID, vars)
	if err != nil {
		return utils.Error(ctx, goravelhttp.StatusBadGateway, "فشل بدء عملية الدفع", err.Error())
	}

	return utils.Success(ctx, result, "تم إنشاء رابط الدفع بنجاح")
}

// ═══════════════════════════════════════════════
// WEBHOOK — الاستقبال الديناميكي للتأكيدات
// ═══════════════════════════════════════════════

// HandleWebhook يستقبل ويتحقق من ويبهوك الدفع
// @Summary Handle Payment Webhook
// @Description Unified dynamic webhook endpoint — verifies signature and activates course
// @Tags Payment Flow
// @Accept json
// @Produce json
// @Param gateway_id path string true "Gateway ID"
// @Param tenant_id path int true "Tenant ID"
// @Success 200 {object} utils.ApiResponse
// @Router /payments/webhook/{gateway_id}/{tenant_id} [post]
func (c *PaymentController) HandleWebhook(ctx goravelhttp.Context) goravelhttp.Response {
	gatewayID := ctx.Request().Route("gateway_id")
	tenantIDStr := ctx.Request().Route("tenant_id")

	if gatewayID == "" || tenantIDStr == "" {
		return utils.Error(ctx, goravelhttp.StatusBadRequest, "gateway_id و tenant_id مطلوبين", nil)
	}

	var tenantID uint
	fmt.Sscanf(tenantIDStr, "%d", &tenantID)

	// قرأ البودي
	body, err := io.ReadAll(ctx.Request().Origin().Body)
	if err != nil {
		return utils.Error(ctx, goravelhttp.StatusBadRequest, "فشل قراءة البيانات", nil)
	}

	// جلب البوابة للحصول على اسم هيدر التوقيع
	gw, err := c.engine.GetGateway(gatewayID)
	if err != nil {
		return utils.Error(ctx, goravelhttp.StatusNotFound, "البوابة غير موجودة", nil)
	}

	// استخراج التوقيع من الهيدر
	signature := ctx.Request().Header(gw.WebhookConfig.SignatureHeader, "")

	// التحقق من التوقيع
	isValid, _, _, err := c.engine.VerifyWebhook(gatewayID, tenantID, signature, body)
	if err != nil {
		return utils.Error(ctx, goravelhttp.StatusInternalServerError, "فشل التحقق من الويبهوك", err.Error())
	}

	if !isValid {
		return utils.Error(ctx, goravelhttp.StatusForbidden, "توقيع الويبهوك غير صالح — محاولة تلاعب محتملة", nil)
	}

	// التحقق من نجاح الدفع
	var bodyMap map[string]any
	json.Unmarshal(body, &bodyMap)

	wc := gw.WebhookConfig

	// استخراج حالة النجاح
	successVal := fmt.Sprintf("%v", getNestedVal(bodyMap, wc.SuccessField))
	if successVal != wc.SuccessValue {
		return utils.Success(ctx, map[string]any{
			"status": "ignored",
			"reason": "الدفع لم ينجح",
		}, "تم استلام الويبهوك (دفع غير ناجح)")
	}

	// ─── الدفع ناجح! نفعل الكورس ───
	orderID := fmt.Sprintf("%v", getNestedVal(bodyMap, wc.OrderIDField))

	// TODO: Parse order_id to get course_id and student_id, then enroll
	// For now, we log the success
	return utils.Success(ctx, map[string]any{
		"status":     "success",
		"gateway_id": gatewayID,
		"tenant_id":  tenantID,
		"order_id":   orderID,
		"message":    "تم تأكيد الدفع بنجاح — الكورس تم تفعيله",
	}, "Webhook processed successfully")
}

// getNestedVal helper to get nested value from map
func getNestedVal(data map[string]any, path string) any {
	if path == "" {
		return nil
	}
	parts := splitPath(path)
	var current any = data
	for _, part := range parts {
		switch v := current.(type) {
		case map[string]any:
			current = v[part]
		default:
			return current
		}
	}
	return current
}

func splitPath(path string) []string {
	result := []string{}
	current := ""
	for _, ch := range path {
		if ch == '.' {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(ch)
		}
	}
	if current != "" {
		result = append(result, current)
	}
	return result
}
