package models

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// PaymentGateway بوابة دفع عامة يديرها السوبر أدمن (MongoDB)
// تحتوي على "القالب" الكامل لكيفية التواصل مع بوابة الدفع
type PaymentGateway struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	GatewayID       string             `bson:"gateway_id" json:"gateway_id"`             // معرف فريد: paymob_egypt, stripe, fawry
	Name            string             `bson:"name" json:"name"`                         // الاسم المعروض
	Logo            string             `bson:"logo" json:"logo"`                         // رابط اللوجو
	IsActive        bool               `bson:"is_active" json:"is_active"`               // مفعلة عالمياً؟
	ConfigSchema    []ConfigField      `bson:"config_schema" json:"config_schema"`       // الحقول اللي المدرس لازم يملاها
	RequestTemplate RequestTemplate    `bson:"request_template" json:"request_template"` // قالب الـ API Request
	WebhookConfig   WebhookConfig      `bson:"webhook_config" json:"webhook_config"`     // إعدادات التحقق من الـ Webhook
}

// ConfigField حقل في نموذج إعداد البوابة — المدرس بيملاه
type ConfigField struct {
	Key         string `bson:"key" json:"key"`                 // مثل api_key, integration_id
	Label       string `bson:"label" json:"label"`             // الاسم المعروض
	Type        string `bson:"type" json:"type"`               // string, number, select
	IsRequired  bool   `bson:"is_required" json:"is_required"` // مطلوب؟
	Placeholder string `bson:"placeholder" json:"placeholder"` // نص توضيحي
}

// RequestTemplate قالب الريكويست اللي بيتبعت لبوابة الدفع
type RequestTemplate struct {
	AuthURL       string         `bson:"auth_url" json:"auth_url"`               // رابط المصادقة (لو موجود)
	AuthMethod    string         `bson:"auth_method" json:"auth_method"`         // POST/GET
	AuthHeaders   map[string]any `bson:"auth_headers" json:"auth_headers"`       // هيدرز المصادقة
	AuthBody      map[string]any `bson:"auth_body" json:"auth_body"`             // بودي المصادقة
	AuthTokenPath string         `bson:"auth_token_path" json:"auth_token_path"` // مسار التوكن في الاستجابة (مثل "token")

	PaymentURL     string         `bson:"payment_url" json:"payment_url"`         // رابط إنشاء الدفع
	PaymentMethod  string         `bson:"payment_method" json:"payment_method"`   // POST/GET
	PaymentHeaders map[string]any `bson:"payment_headers" json:"payment_headers"` // هيدرز الدفع
	BodyStructure  map[string]any `bson:"body_structure" json:"body_structure"`   // هيكل البودي مع {{VAR}} placeholders

	ResponseURLPath string `bson:"response_url_path" json:"response_url_path"` // مسار رابط الدفع في الاستجابة
}

// WebhookConfig إعدادات التحقق من صحة الـ Webhook
type WebhookConfig struct {
	SignatureHeader string   `bson:"signature_header" json:"signature_header"`             // اسم الهيدر (مثل X-Paymob-Signature)
	HashAlgorithm   string   `bson:"hash_algorithm" json:"hash_algorithm"`                 // sha256, sha512, hmac_sha256
	SecretField     string   `bson:"secret_field" json:"secret_field"`                     // اسم الحقل في credentials اللي فيه السيكرت (مثل hmac_secret)
	VerifyMethod    string   `bson:"verify_method" json:"verify_method"`                   // concatenate_values, raw_body
	ConcatOrder     []string `bson:"concat_order,omitempty" json:"concat_order,omitempty"` // ترتيب القيم للتجميع (Paymob style)
	SuccessField    string   `bson:"success_field" json:"success_field"`                   // المسار في البودي اللي بيأكد النجاح
	SuccessValue    string   `bson:"success_value" json:"success_value"`                   // القيمة اللي بتأكد النجاح
	OrderIDField    string   `bson:"order_id_field" json:"order_id_field"`                 // المسار في البودي اللي فيه رقم الطلب
	AmountField     string   `bson:"amount_field" json:"amount_field"`                     // المسار في البودي اللي فيه المبلغ
}
