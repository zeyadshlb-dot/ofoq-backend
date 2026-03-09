package seeders

import (
	"goravel/app/facades"
	"goravel/app/models"
)

type SuperAdminSeeder struct {
}

// Signature The name and signature of the seeder.
func (s *SuperAdminSeeder) Signature() string {
	return "SuperAdminSeeder"
}

// Run executes the seeder logic.
func (s *SuperAdminSeeder) Run() error {
	count, _ := facades.Orm().Query().Model(&models.SuperAdmin{}).Where("phone = ?", "01000000000").Count()
	if count > 0 {
		return nil
	}

	password, _ := facades.Hash().Make("password")

	admin := models.SuperAdmin{
		Phone:    "01000000000",
		Password: password,
		Name:     "Owner",
		Role:     "super_admin",
	}

	return facades.Orm().Query().Create(&admin)
}
