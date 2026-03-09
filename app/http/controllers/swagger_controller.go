package controllers

import (
	"github.com/goravel/framework/contracts/http"
)

type SwaggerController struct {
}

func NewSwaggerController() *SwaggerController {
	return &SwaggerController{}
}

func (r *SwaggerController) Index(ctx http.Context) http.Response {
	return ctx.Response().View().Make("swagger.tmpl")
}
