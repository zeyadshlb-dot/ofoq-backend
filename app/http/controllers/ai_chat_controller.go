package controllers

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	ghttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	aiService "goravel/app/services/ai"
	"goravel/app/utils"
)

type AiChatController struct {
	walletService *aiService.AiWalletService
}

func NewAiChatController() *AiChatController {
	return &AiChatController{
		walletService: aiService.NewAiWalletService(),
	}
}


func (c *AiChatController) Chat(ctx ghttp.Context) ghttp.Response {
	var instructor models.Instructor
	if err := facades.Auth(ctx).Guard("instructor").User(&instructor); err != nil {
		return utils.Error(ctx, http.StatusUnauthorized, "غير مصرح لك بالدخول", nil)
	}

	// 1. Get Tenant ID
	var tenant models.Tenant
	facades.Orm().Query().Where("instructor_id = ?", instructor.ID).First(&tenant)
	if tenant.ID == 0 {
		return utils.Error(ctx, http.StatusNotFound, "لم يتم العثور على منصة تابعة لك", nil)
	}

	// 2. Parse payload
	var req struct {
		Message    string `json:"message"`
		Mode       string `json:"mode"` // "normal" or "thinking"
		Stream     bool   `json:"stream"`
		History    []any  `json:"history"`
	}
	if err := ctx.Request().Bind(&req); err != nil {
		return utils.Error(ctx, http.StatusBadRequest, "طلب غير صالح", err.Error())
	}

	if req.Message == "" {
		return utils.Error(ctx, http.StatusBadRequest, "الرسالة مطلوبة", nil)
	}

	// 3. Deduct Points (Pre-deduct a base value or estimate)
	// Base cost: 1 point for normal, 5 for thinking (estimated)
	pointsToDeduct := 1.0
	if req.Mode == "thinking" {
		pointsToDeduct = 5.0
	}
	
	// Better estimation: 1 point per 1000 characters (approx tokens)
	charCount := len(req.Message)
	pointsToDeduct += float64(charCount) / 1000.0
	if req.Mode == "thinking" {
		pointsToDeduct *= 2 // Multiplying for reasoning effort
	}

	description := fmt.Sprintf("استخدام الذكاء الاصطناعي (%s): %s", req.Mode, req.Message)
	if len(description) > 50 {
		description = description[:47] + "..."
	}

	if err := c.walletService.DeductPoints(tenant.ID, pointsToDeduct, description); err != nil {
		return utils.Error(ctx, http.StatusPaymentRequired, "رصيد الـ AI غير كافٍ. بريد الشحن للاستمرار.", err.Error())
	}

	// 4. Fetch Stats for context
	studentsCount, _ := facades.Orm().Query().Table("students").Where("tenant_id = ?", tenant.ID).Count()
	coursesCount, _ := facades.Orm().Query().Table("tenant_courses").Where("tenant_id = ?", tenant.ID).Count()
	examsCount, _ := facades.Orm().Query().Table("exams").Where("tenant_id = ?", tenant.ID).Count()

	// 5. Prepare Groq Request
	model := "openai/gpt-oss-120b"
	systemPrompt := fmt.Sprintf(`أنت مساعد ذكي لمنصة "أفق" (Ofoq).
معلومات السياق الحالية:
- اسم المعلم: %s
- اسم المنصة: %s
- عدد الطلاب: %d
- عدد الكورسات: %d
- عدد الامتحانات: %d

تعليمات صارمة:
1. أجب دائماً باللغة العربية بأسلوب مهذب ومحفز يليق بمعلم محترف.
2. لا تخرج عن سياق التعليم والمنصة إلا إذا طلب المعلم ذلك بشكل صريح.
3. ساعد المعلم في مهامه مثل (تحضير الدروس، كتابة أسئلة، اقتراح أفكار تعليمية).
4. حافظ على سرية البيانات ولا تذكر أي كود برمجي للمنصة إلا إذا سُئلت عن كيفية عمل ميزة معينة.`, instructor.Name, tenant.Name, studentsCount, coursesCount, examsCount)

	if req.Mode == "thinking" {
		systemPrompt += "\n5. اتبع أسلوب التفكير العميق والتحليل المفصل. ابدأ إجابتك بتحليل للمشكلة ثم الحل."
	}

	messages := []map[string]string{
		{"role": "system", "content": systemPrompt},
	}
	
	// Add history if exists
	for _, h := range req.History {
		if m, ok := h.(map[string]any); ok {
			role, _ := m["role"].(string)
			content, _ := m["content"].(string)
			if role != "" && content != "" {
				messages = append(messages, map[string]string{"role": role, "content": content})
			}
		}
	}

	messages = append(messages, map[string]string{"role": "user", "content": req.Message})

	groqReqBody := map[string]any{
		"model":       model,
		"messages":      messages,
		"temperature":   1,
		"max_tokens":    8192,
		"top_p":         1,
		"stream":        req.Stream,
	}
	
	if req.Mode == "thinking" {
		groqReqBody["reasoning_effort"] = "medium"
	}

	jsonBody, _ := json.Marshal(groqReqBody)
	hReq, _ := http.NewRequest("POST", facades.Config().GetString("app.groq_api_url"), bytes.NewBuffer(jsonBody))
	hReq.Header.Set("Authorization", "Bearer "+facades.Config().GetString("app.groq_api_key"))
	hReq.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(hReq)
	if err != nil {
		return utils.Error(ctx, http.StatusInternalServerError, "تعذر الاتصال بمزود الذكاء الاصطناعي", err.Error())
	}

	if req.Stream {
		// Handle Streaming
		ctx.Response().Header("Content-Type", "text/event-stream")
		ctx.Response().Header("Cache-Control", "no-cache")
		ctx.Response().Header("Connection", "keep-alive")
		
		rawWriter := ctx.Response().Writer()
		reader := bufio.NewReader(resp.Body)
		defer resp.Body.Close()

		for {
			line, err := reader.ReadBytes('\n')
			if err != nil {
				if err == io.EOF {
					break
				}
				break
			}
			rawWriter.Write(line)
			if f, ok := rawWriter.(http.Flusher); ok {
				f.Flush()
			}
		}
		return nil // End of stream
	} else {
		// Non-streaming
		defer resp.Body.Close()
		body, _ := io.ReadAll(resp.Body)
		var result map[string]any
		json.Unmarshal(body, &result)
		return ctx.Response().Json(resp.StatusCode, result)
	}
}
