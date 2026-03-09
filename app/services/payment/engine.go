package payment

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/models"

	"go.mongodb.org/mongo-driver/mongo/options"
)

// PaymentEngineService محرك تنفيذ عمليات الدفع الديناميكي
type PaymentEngineService struct{}

func NewPaymentEngineService() *PaymentEngineService {
	return &PaymentEngineService{}
}

// ─────────────────────────────────────────────
// GATEWAY CRUD (Admin)
// ─────────────────────────────────────────────

func (s *PaymentEngineService) getCollection(name string) interface{} {
	dbName := facades.Config().GetString("MONGO_DATABASE", "ofoq_mongo_db")
	return database.MongoClient.Database(dbName).Collection(name)
}

func (s *PaymentEngineService) mongoDB() string {
	return facades.Config().GetString("MONGO_DATABASE", "ofoq_mongo_db")
}

// ListGateways يجلب جميع بوابات الدفع
func (s *PaymentEngineService) ListGateways() ([]models.PaymentGateway, error) {
	col := database.MongoClient.Database(s.mongoDB()).Collection("payment_gateways")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	cursor, err := col.Find(ctx, map[string]any{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var gateways []models.PaymentGateway
	if err := cursor.All(ctx, &gateways); err != nil {
		return nil, err
	}
	return gateways, nil
}

// GetGateway يجلب بوابة دفع بالمعرف
func (s *PaymentEngineService) GetGateway(gatewayID string) (*models.PaymentGateway, error) {
	col := database.MongoClient.Database(s.mongoDB()).Collection("payment_gateways")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var gw models.PaymentGateway
	err := col.FindOne(ctx, map[string]string{"gateway_id": gatewayID}).Decode(&gw)
	if err != nil {
		return nil, fmt.Errorf("البوابة غير موجودة")
	}
	return &gw, nil
}

// UpsertGateway يضيف أو يعدل بوابة دفع
func (s *PaymentEngineService) UpsertGateway(gw models.PaymentGateway) error {
	col := database.MongoClient.Database(s.mongoDB()).Collection("payment_gateways")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := map[string]string{"gateway_id": gw.GatewayID}
	opts := options.Replace().SetUpsert(true)
	_, err := col.ReplaceOne(ctx, filter, gw, opts)
	return err
}

// DeleteGateway يحذف بوابة دفع
func (s *PaymentEngineService) DeleteGateway(gatewayID string) error {
	col := database.MongoClient.Database(s.mongoDB()).Collection("payment_gateways")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := col.DeleteOne(ctx, map[string]string{"gateway_id": gatewayID})
	return err
}

// ─────────────────────────────────────────────
// TENANT GATEWAY OPERATIONS
// ─────────────────────────────────────────────

// SaveTenantGateway يحفظ بيانات المدرس المشفرة لبوابة دفع
func (s *PaymentEngineService) SaveTenantGateway(tenantID uint, gatewayID string, credentialsJSON string, isActive bool) error {
	col := database.MongoClient.Database(s.mongoDB()).Collection("tenant_gateways")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// تشفير المفاتيح
	encrypted, err := Encrypt(credentialsJSON)
	if err != nil {
		return fmt.Errorf("فشل تشفير المفاتيح: %w", err)
	}

	tg := models.TenantGateway{
		TenantID:    tenantID,
		GatewayID:   gatewayID,
		Credentials: encrypted,
		IsActive:    isActive,
	}

	filter := map[string]any{"tenant_id": tenantID, "gateway_id": gatewayID}
	opts := options.Replace().SetUpsert(true)
	_, err = col.ReplaceOne(ctx, filter, tg, opts)
	return err
}

// GetTenantGateway يجلب بيانات بوابة المدرس
func (s *PaymentEngineService) GetTenantGateway(tenantID uint, gatewayID string) (*models.TenantGateway, error) {
	col := database.MongoClient.Database(s.mongoDB()).Collection("tenant_gateways")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var tg models.TenantGateway
	err := col.FindOne(ctx, map[string]any{"tenant_id": tenantID, "gateway_id": gatewayID}).Decode(&tg)
	if err != nil {
		return nil, fmt.Errorf("بوابة الدفع غير مفعلة لهذه المنصة")
	}
	return &tg, nil
}

// ListTenantGateways يجلب جميع بوابات المدرس
func (s *PaymentEngineService) ListTenantGateways(tenantID uint) ([]map[string]any, error) {
	col := database.MongoClient.Database(s.mongoDB()).Collection("tenant_gateways")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := col.Find(ctx, map[string]any{"tenant_id": tenantID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var results []map[string]any
	for cursor.Next(ctx) {
		var tg models.TenantGateway
		if err := cursor.Decode(&tg); err != nil {
			continue
		}
		// لا نرجع المفاتيح المشفرة — بس نرجع الميتا داتا
		results = append(results, map[string]any{
			"id":         tg.ID,
			"tenant_id":  tg.TenantID,
			"gateway_id": tg.GatewayID,
			"is_active":  tg.IsActive,
			"configured": tg.Credentials != "",
		})
	}
	return results, nil
}

// ─────────────────────────────────────────────
// PAYMENT ENGINE — محرك التنفيذ
// ─────────────────────────────────────────────

// InitiatePaymentResult نتيجة بدء عملية الدفع
type InitiatePaymentResult struct {
	PaymentURL  string `json:"payment_url"`
	RawResponse any    `json:"raw_response,omitempty"`
}

// InitiatePayment ينفذ عملية الدفع الديناميكية
// 1. جلب القالب  2. فك المفاتيح  3. تعويض المتغيرات  4. إرسال الريكويست
func (s *PaymentEngineService) InitiatePayment(tenantID uint, gatewayID string, vars map[string]string) (*InitiatePaymentResult, error) {
	// 1. جلب قالب البوابة
	gw, err := s.GetGateway(gatewayID)
	if err != nil {
		return nil, err
	}
	if !gw.IsActive {
		return nil, fmt.Errorf("بوابة الدفع غير مفعلة")
	}

	// 2. جلب وفك تشفير مفاتيح المدرس
	tg, err := s.GetTenantGateway(tenantID, gatewayID)
	if err != nil {
		return nil, err
	}
	if !tg.IsActive {
		return nil, fmt.Errorf("بوابة الدفع غير مفعلة لهذه المنصة")
	}

	decrypted, err := Decrypt(tg.Credentials)
	if err != nil {
		return nil, fmt.Errorf("فشل فك تشفير المفاتيح")
	}

	var creds map[string]string
	if err := json.Unmarshal([]byte(decrypted), &creds); err != nil {
		return nil, fmt.Errorf("بيانات المفاتيح تالفة")
	}

	// ضم المفاتيح مع المتغيرات المُمررة
	allVars := make(map[string]string)
	for k, v := range creds {
		allVars["TENANT_"+strings.ToUpper(k)] = v
	}
	for k, v := range vars {
		allVars[k] = v
	}

	tmpl := gw.RequestTemplate

	// 3. مرحلة المصادقة (لو موجودة)
	if tmpl.AuthURL != "" {
		authBody := s.injectVarsMap(tmpl.AuthBody, allVars)
		authHeaders := s.injectVarsMap(tmpl.AuthHeaders, allVars)

		respBody, err := s.doHTTPRequest(tmpl.AuthMethod, tmpl.AuthURL, authHeaders, authBody)
		if err != nil {
			return nil, fmt.Errorf("فشل المصادقة مع البوابة: %w", err)
		}

		// استخراج التوكن
		if tmpl.AuthTokenPath != "" {
			token := s.extractFromJSON(respBody, tmpl.AuthTokenPath)
			allVars["TENANT_TOKEN"] = token
		}
	}

	// 4. إنشاء طلب الدفع
	paymentBody := s.injectVarsMap(tmpl.BodyStructure, allVars)
	paymentHeaders := s.injectVarsMap(tmpl.PaymentHeaders, allVars)
	paymentURL := s.injectVarsString(tmpl.PaymentURL, allVars)

	respBody, err := s.doHTTPRequest(tmpl.PaymentMethod, paymentURL, paymentHeaders, paymentBody)
	if err != nil {
		return nil, fmt.Errorf("فشل إنشاء طلب الدفع: %w", err)
	}

	// 5. استخراج رابط الدفع
	var respData any
	json.Unmarshal(respBody, &respData)

	payURL := ""
	if tmpl.ResponseURLPath != "" {
		payURL = s.extractFromJSON(respBody, tmpl.ResponseURLPath)
	}

	return &InitiatePaymentResult{
		PaymentURL:  payURL,
		RawResponse: respData,
	}, nil
}

// ─────────────────────────────────────────────
// WEBHOOK VERIFICATION — التحقق من الويبهوك
// ─────────────────────────────────────────────

// VerifyWebhook يتحقق من صحة الويبهوك بناءً على الإعدادات المخزنة
func (s *PaymentEngineService) VerifyWebhook(gatewayID string, tenantID uint, signature string, body []byte) (bool, *models.PaymentGateway, map[string]string, error) {
	// جلب البوابة
	gw, err := s.GetGateway(gatewayID)
	if err != nil {
		return false, nil, nil, err
	}

	// جلب المفاتيح
	tg, err := s.GetTenantGateway(tenantID, gatewayID)
	if err != nil {
		return false, nil, nil, err
	}

	decrypted, err := Decrypt(tg.Credentials)
	if err != nil {
		return false, nil, nil, fmt.Errorf("فشل فك تشفير المفاتيح")
	}

	var creds map[string]string
	json.Unmarshal([]byte(decrypted), &creds)

	wc := gw.WebhookConfig
	secret := creds[wc.SecretField]

	// حساب التوقيع
	var computedHash string
	switch wc.HashAlgorithm {
	case "hmac_sha256":
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write(body)
		computedHash = hex.EncodeToString(mac.Sum(nil))
	case "hmac_sha512":
		mac := hmac.New(sha512.New, []byte(secret))
		mac.Write(body)
		computedHash = hex.EncodeToString(mac.Sum(nil))
	case "sha256":
		// Concatenate values style (Paymob)
		if wc.VerifyMethod == "concatenate_values" && len(wc.ConcatOrder) > 0 {
			var bodyMap map[string]any
			json.Unmarshal(body, &bodyMap)
			concat := ""
			for _, field := range wc.ConcatOrder {
				concat += fmt.Sprintf("%v", s.getNestedValue(bodyMap, field))
			}
			concat += secret
			h := sha256.Sum256([]byte(concat))
			computedHash = hex.EncodeToString(h[:])
		} else {
			h := sha256.Sum256(append(body, []byte(secret)...))
			computedHash = hex.EncodeToString(h[:])
		}
	case "sha512":
		if wc.VerifyMethod == "concatenate_values" && len(wc.ConcatOrder) > 0 {
			var bodyMap map[string]any
			json.Unmarshal(body, &bodyMap)
			concat := ""
			for _, field := range wc.ConcatOrder {
				concat += fmt.Sprintf("%v", s.getNestedValue(bodyMap, field))
			}
			concat += secret
			h := sha512.Sum512([]byte(concat))
			computedHash = hex.EncodeToString(h[:])
		} else {
			h := sha512.Sum512(append(body, []byte(secret)...))
			computedHash = hex.EncodeToString(h[:])
		}
	default:
		return false, nil, nil, fmt.Errorf("خوارزمية تشفير غير معروفة: %s", wc.HashAlgorithm)
	}

	isValid := hmac.Equal([]byte(computedHash), []byte(signature))

	return isValid, gw, creds, nil
}

// ─────────────────────────────────────────────
// HELPER FUNCTIONS
// ─────────────────────────────────────────────

// injectVarsMap يعوض المتغيرات {{VAR}} في map
func (s *PaymentEngineService) injectVarsMap(data map[string]any, vars map[string]string) map[string]any {
	if data == nil {
		return nil
	}
	result := make(map[string]any)
	for k, v := range data {
		switch val := v.(type) {
		case string:
			result[k] = s.injectVarsString(val, vars)
		case map[string]any:
			result[k] = s.injectVarsMap(val, vars)
		default:
			result[k] = v
		}
	}
	return result
}

// injectVarsString يعوض {{VAR}} في نص
func (s *PaymentEngineService) injectVarsString(text string, vars map[string]string) string {
	for k, v := range vars {
		text = strings.ReplaceAll(text, "{{"+k+"}}", v)
	}
	return text
}

// doHTTPRequest ينفذ HTTP request ويرجع البودي
func (s *PaymentEngineService) doHTTPRequest(method, url string, headers, body map[string]any) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		reqBody = bytes.NewBuffer(jsonBody)
	}

	req, err := http.NewRequest(strings.ToUpper(method), url, reqBody)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, fmt.Sprintf("%v", v))
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	return io.ReadAll(resp.Body)
}

// extractFromJSON يستخرج قيمة من JSON response بمسار (مثل "data.token")
func (s *PaymentEngineService) extractFromJSON(data []byte, path string) string {
	parts := strings.Split(path, ".")
	var current any
	json.Unmarshal(data, &current)

	for _, part := range parts {
		switch v := current.(type) {
		case map[string]any:
			current = v[part]
		default:
			return fmt.Sprintf("%v", current)
		}
	}
	return fmt.Sprintf("%v", current)
}

// getNestedValue يجلب قيمة متداخلة من map
func (s *PaymentEngineService) getNestedValue(data map[string]any, path string) any {
	parts := strings.Split(path, ".")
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
