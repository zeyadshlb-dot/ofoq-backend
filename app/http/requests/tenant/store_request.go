package tenant

import (
	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/validation"
)

type StoreRequest struct {
	Name         string `form:"name" json:"name"`
	Slug         string `form:"slug" json:"slug"`
	PlatformType string `form:"platform_type" json:"platform_type"`
}

func (r *StoreRequest) Authorize(ctx http.Context) error {
	return nil
}

func (r *StoreRequest) Rules(ctx http.Context) map[string]string {
	return map[string]string{
		"name":          "required|string|min_len:3|max_len:255",
		"slug":          "required|string|min_len:3|max_len:255", // can add alpha_dash later
		"platform_type": "string|in:solo,academy",
	}
}

func (r *StoreRequest) Messages(ctx http.Context) map[string]string {
	return map[string]string{
		"name.required": "يجب إدخال اسم المنصة",
		"slug.required": "يجب إدخال المعرف الفريد للمنصة",
	}
}

func (r *StoreRequest) Attributes(ctx http.Context) map[string]string {
	return map[string]string{}
}

func (r *StoreRequest) PrepareForValidation(ctx http.Context, data validation.Data) error {
	return nil
}

