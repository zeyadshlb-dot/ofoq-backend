package seeders

import (
	"log"

	"goravel/app/facades"
	"goravel/app/models"
)

type LivePackageSeeder struct{}

// Signature The name and signature of the seeder.
func (s *LivePackageSeeder) Signature() string {
	return "LivePackageSeeder"
}

// Run executes the seeder logic.
func (s *LivePackageSeeder) Run() error {
	log.Println("🌱 Seeding Live Pricing Packages...")

	packages := []models.LivePricingPackage{
		{
			NameAr:       "باقة البث الأساسية (50 دقيقة)",
			PriceQirsh:   2500, // 25 EGP
			TotalMinutes: 50,
			MaxCapacity:  100,
			IsActive:     true,
		},
		{
			NameAr:       "باقة البث الاحترافية (200 دقيقة)",
			PriceQirsh:   9000, // 90 EGP
			TotalMinutes: 200,
			MaxCapacity:  500,
			IsActive:     true,
		},
		{
			NameAr:       "باقة البث المفتوحة (Unlimited Capacity - 500 Min)",
			PriceQirsh:   25000, // 250 EGP
			TotalMinutes: 500,
			MaxCapacity:  2000,
			IsActive:     true,
		},
	}

	for _, pkg := range packages {
		var existing models.LivePricingPackage
		err := facades.Orm().Query().Where("name_ar = ?", pkg.NameAr).First(&existing)
		if err != nil || existing.ID == 0 {
			if err := facades.Orm().Query().Create(&pkg); err != nil {
				log.Printf("Failed to create package %s: %v", pkg.NameAr, err)
			}
		}
	}

	log.Println("✅ Live Pricing Packages seeding complete!")
	return nil
}
