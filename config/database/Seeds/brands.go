// database/seeds/brands.go
package seeds

import (
	"github.com/syeali-bp/go-practice/internal/catalog/models"
	"gorm.io/gorm"
)

func SeedBrands(db *gorm.DB, manufacturers map[string]string, verticals map[string]string) error {
	// manufacturers map: {"The Coca-Cola Company": "uuid-1", "Gujarat Cooperative Milk Marketing Federation": "uuid-2", "Kingston Technology": "uuid-3"}
	// verticals map: {"mart": "uuid-v1", "computer": "uuid-v2"}

	brands := []models.Brand{
		// ====== BEVERAGE BRANDS ======
		{
			ManufacturerID: stringPtr(manufacturers["The Coca-Cola Company"]),
			Name:           "Coca-Cola",
			NormalizedName: "coca cola",
			Aliases:        []string{"Coke", "Coca Cola", "Coca-Cola"},
			LogoURL:        "https://cdn.example.com/brands/cocacola.png",
			Verticals:      []string{"mart"},
			Status:         "active",
		},

		// ====== DAIRY BRANDS ======
		{
			ManufacturerID: stringPtr(manufacturers["Gujarat Cooperative Milk Marketing Federation"]),
			Name:           "Amul",
			NormalizedName: "amul",
			Aliases:        []string{"AMUL", "Amul Dairy"},
			LogoURL:        "https://cdn.example.com/brands/amul.png",
			Verticals:      []string{"mart"},
			Status:         "active",
		},

		// ====== COMPUTER BRANDS ======
		{
			ManufacturerID: stringPtr(manufacturers["Kingston Technology"]),
			Name:           "Kingston",
			NormalizedName: "kingston",
			Aliases:        []string{"KINGSTON", "Kingston HyperX"},
			LogoURL:        "https://cdn.example.com/brands/kingston.png",
			Verticals:      []string{"computer"},
			Status:         "active",
		},
	}

	for i := range brands {
		// normalized_name is globally unique, so it is the stable identity for a
		// brand seed. FirstOrCreate makes startup seeding safe after a partial run.
		if err := db.Where("normalized_name = ?", brands[i].NormalizedName).
			FirstOrCreate(&brands[i]).Error; err != nil {
			return err
		}
	}

	return nil
}

func stringPtr(s string) *string {
	return &s
}
