package controllers

import (
	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
	"goravel/app/scopes"
)

type SystemVersionController struct {
}

func NewSystemVersionController() *SystemVersionController {
	return &SystemVersionController{}
}

// Index lists all system versions
// @Summary List versions
// @Description Get release history of the application
// @Tags System Management
// @Produce json
// @Success 200 {array} models.SystemVersion
// @Router /versions [get]
func (r *SystemVersionController) Index(ctx http.Context) http.Response {
	var versions []models.SystemVersion
	facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Order("created_at desc").Find(&versions)
	return ctx.Response().Json(http.StatusOK, versions)
}

// Store releases a new version
// @Summary Create version
// @Description Register a new release with notes
// @Tags System Management
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param version_code formData string true "Version string (v1.x)"
// @Param release_notes formData string true "JSON string of notes"
// @Param is_critical formData bool false "Is mandatory update"
// @Success 201 {object} models.SystemVersion
// @Failure 500 {object} map[string]interface{}
// @Router /versions [post]
func (r *SystemVersionController) Store(ctx http.Context) http.Response {
	code := ctx.Request().Input("version_code")
	notes := ctx.Request().Input("release_notes")
	critical := ctx.Request().InputBool("is_critical")

	version := models.SystemVersion{
		VersionCode:  code,
		ReleaseNotes: notes,
		IsCritical:   critical,
	}

	if err := facades.Orm().Query().Scopes(scopes.TenantScope(ctx)).Create(&version); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, map[string]any{"error": err.Error()})
	}

	return ctx.Response().Json(http.StatusCreated, version)
}
