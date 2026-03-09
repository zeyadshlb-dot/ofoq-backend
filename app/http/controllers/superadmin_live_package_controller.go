package controllers

import (
	"strconv"

	"github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	"goravel/app/models"
)

type SuperadminLivePackageController struct {
	// Dependent services
}

func NewSuperadminLivePackageController() *SuperadminLivePackageController {
	return &SuperadminLivePackageController{}
}

// Index get all packages
func (r *SuperadminLivePackageController) Index(ctx http.Context) http.Response {
	var packages []models.LivePricingPackage
	if err := facades.Orm().Query().Find(&packages); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"error": "Failed to retrieve packages",
		})
	}
	return ctx.Response().Json(http.StatusOK, packages)
}

// Store create new package
func (r *SuperadminLivePackageController) Store(ctx http.Context) http.Response {
	var payload struct {
		NameAr       string `json:"name_ar"`
		PriceQirsh   int    `json:"price_qirsh"`
		TotalMinutes int    `json:"total_minutes"`
		MaxCapacity  int    `json:"max_capacity"`
		IsActive     bool   `json:"is_active"`
	}

	if err := ctx.Request().Bind(&payload); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "Invalid request"})
	}

	pkg := models.LivePricingPackage{
		NameAr:       payload.NameAr,
		PriceQirsh:   payload.PriceQirsh,
		TotalMinutes: payload.TotalMinutes,
		MaxCapacity:  payload.MaxCapacity,
		IsActive:     payload.IsActive,
	}

	if err := facades.Orm().Query().Create(&pkg); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": "Failed to create package"})
	}

	return ctx.Response().Json(http.StatusCreated, pkg)
}

// Update modify package
func (r *SuperadminLivePackageController) Update(ctx http.Context) http.Response {
	idStr := ctx.Request().Input("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "Invalid ID"})
	}

	var pkg models.LivePricingPackage
	if err := facades.Orm().Query().Where("id", id).First(&pkg); err != nil || pkg.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, http.Json{"error": "Package not found"})
	}

	var payload struct {
		NameAr       string `json:"name_ar"`
		PriceQirsh   int    `json:"price_qirsh"`
		TotalMinutes int    `json:"total_minutes"`
		MaxCapacity  int    `json:"max_capacity"`
		IsActive     bool   `json:"is_active"`
	}

	if err := ctx.Request().Bind(&payload); err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "Invalid request"})
	}

	pkg.NameAr = payload.NameAr
	pkg.PriceQirsh = payload.PriceQirsh
	pkg.TotalMinutes = payload.TotalMinutes
	pkg.MaxCapacity = payload.MaxCapacity
	pkg.IsActive = payload.IsActive

	if err := facades.Orm().Query().Save(&pkg); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": "Failed to update package"})
	}

	return ctx.Response().Json(http.StatusOK, pkg)
}

// Destroy delete package
func (r *SuperadminLivePackageController) Destroy(ctx http.Context) http.Response {
	idStr := ctx.Request().Input("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{"error": "Invalid ID"})
	}

	if _, err := facades.Orm().Query().Where("id", id).Delete(&models.LivePricingPackage{}); err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{"error": "Failed to delete package"})
	}
	return ctx.Response().Json(http.StatusOK, http.Json{"message": "Package deleted"})
}
