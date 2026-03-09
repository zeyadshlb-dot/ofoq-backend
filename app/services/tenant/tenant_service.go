package tenant

import (
	"context"

	"goravel/app/database"
	"goravel/app/facades"
	"goravel/app/models"
)

type TenantService struct{}

func NewTenantService() *TenantService {
	return &TenantService{}
}

func (s *TenantService) CreateTenant(instructor models.Instructor, name string, slug string, pType string) (*models.Tenant, error) {
	tenant := models.Tenant{
		InstructorID: instructor.ID,
		Name:         name,
		Slug:         slug,
		PlatformType: pType,
		Status:       "active",
	}

	if err := facades.Orm().Query().Create(&tenant); err != nil {
		return nil, err
	}

	// Create Financial Agreement (1-to-1)
	agreement := models.TenantFinancialAgreement{
		TenantID:                 tenant.ID,
		FreeStorageGb:            5,
		OfoqCommissionPercentage: 10, // Default 10%
	}
	_ = facades.Orm().Query().Create(&agreement)

	// Create AI Wallet (1-to-1)
	aiWallet := models.AiWallet{
		TenantID:      tenant.ID,
		Balance:       0,
		TotalConsumed: 0,
	}
	_ = facades.Orm().Query().Create(&aiWallet)

	// Initialize MongoDB UI Layout
	s.initMongoData(slug)

	return &tenant, nil
}

func (s *TenantService) initMongoData(slug string) {
	if database.MongoClient == nil {
		return
	}
	dbName := facades.Config().GetString("MONGO_DATABASE", "ofoq_mongo_db")
	db := database.MongoClient.Database(dbName)

	// UI Layout
	layout := models.TenantUiLayout{
		TenantSlug: slug,
		Theme: map[string]any{
			"primary": "#007bff",
			"font":    "Outfit",
		},
		Pages: []models.Page{
			{Name: "Home", Blocks: []models.Block{}},
		},
	}
	_, _ = db.Collection("tenant_ui_layouts").InsertOne(context.Background(), layout)

	// Auth Schema
	authSchema := models.TenantAuthSchema{
		TenantSlug: slug,
		CustomFields: []models.CustomField{
			{FieldKey: "parent_phone", Label: "Parent Phone", Type: "string", IsRequired: true},
		},
		RegistrationRules: map[string]any{
			"require_approval": false,
		},
	}
	_, _ = db.Collection("tenant_auth_schemas").InsertOne(context.Background(), authSchema)
}
