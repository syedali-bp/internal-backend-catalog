// database/seeds/main.go
package seeds

import (
	"log"

	"github.com/syeali-bp/go-practice/internal/catalog/models"
	"gorm.io/gorm"
)

const (
	defaultCategoryCount            = 7
	defaultBrandCount               = 3
	defaultAttributeDefinitionCount = 7
)

type SeedData struct {
	Verticals     map[string]string // code → UUID
	Categories    map[string]string // slug → UUID
	Manufacturers map[string]string // name → UUID
}

func RunAllSeeds(db *gorm.DB) error {
	log.Println("🌱 Starting catalog seeding...")

	seed := &SeedData{
		Verticals:     make(map[string]string),
		Categories:    make(map[string]string),
		Manufacturers: make(map[string]string),
	}

	// Use transaction - agar kuch fail hua toh sab rollback
	return db.Transaction(func(tx *gorm.DB) error {

		// 1. VERTICALS (No dependencies)
		log.Println("  📊 Seeding verticals...")
		for _, v := range DefaultVerticals {
			if err := tx.Where(models.Vertical{Code: v.Code}).FirstOrCreate(&v).Error; err != nil {
				return err
			}
			seed.Verticals[v.Code] = v.ID
		}
		log.Printf("    ✓ %d verticals seeded\n", len(seed.Verticals))

		// 2. CATEGORIES (Depends on verticals)
		log.Println("📁 Seeding categories...")
		if err := SeedCategories(tx, seed.Verticals); err != nil {
			return err
		}
		// Store category IDs for later use
		var allCats []models.Category
		if err := tx.Find(&allCats).Error; err != nil {
			return err
		}
		for _, cat := range allCats {
			seed.Categories[cat.Slug] = cat.ID
		}
		log.Printf("    ✓ %d categories seeded\n", len(seed.Categories))

		// 3. MANUFACTURERS (No dependencies)
		log.Println("  🏭 Seeding manufacturers...")
		for _, m := range DefaultManufacturers {
			if err := tx.Where(models.Manufacturer{Name: m.Name}).FirstOrCreate(&m).Error; err != nil {
				return err
			}
			seed.Manufacturers[m.Name] = m.ID
		}
		log.Printf("    ✓ %d manufacturers seeded\n", len(seed.Manufacturers))

		// 4. BRANDS (Depends on manufacturers + verticals)
		log.Println("  🏷️ Seeding brands...")
		if err := SeedBrands(tx, seed.Manufacturers, seed.Verticals); err != nil {
			return err
		}
		log.Printf("    ✓ brands seeded\n")

		// 5. ATTRIBUTE DEFINITIONS (Depends on categories)
		log.Println("  📋 Seeding attribute definitions...")
		if err := SeedAttributeDefinitions(tx, seed.Categories); err != nil {
			return err
		}
		log.Printf("    ✓ attribute definitions seeded\n")

		return nil
	})
}

// Check if already seeded
func IsAlreadySeeded(db *gorm.DB) bool {
	seedChecks := []struct {
		model interface{}
		min   int64
	}{
		{model: &models.Vertical{}, min: int64(len(DefaultVerticals))},
		{model: &models.Category{}, min: defaultCategoryCount},
		{model: &models.Manufacturer{}, min: int64(len(DefaultManufacturers))},
		{model: &models.Brand{}, min: defaultBrandCount},
		{model: &models.AttributeDefinition{}, min: defaultAttributeDefinitionCount},
	}

	for _, check := range seedChecks {
		var count int64
		if err := db.Model(check.model).Count(&count).Error; err != nil || count < check.min {
			return false
		}
	}

	return true
}

// SeedOrSkip seeds only if database is empty
func SeedOrSkip(db *gorm.DB) error {
	if IsAlreadySeeded(db) {
		log.Println("✅ Database already seeded, skipping...")
		return nil
	}
	return RunAllSeeds(db)
}
