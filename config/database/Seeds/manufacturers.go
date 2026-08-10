// database/seeds/manufacturers.go
package seeds

import "github.com/syeali-bp/go-practice/internal/catalog/models"

var DefaultManufacturers = []models.Manufacturer{
	// Beverages/FMCG
	{
		Name:    "The Coca-Cola Company",
		Country: "US",
		Website: "https://www.coca-colacompany.com",
		LogoURL: "https://cdn.example.com/logos/cocacola-co.png",
		Status:  "active",
	},

	// Dairy
	{
		Name:    "Gujarat Cooperative Milk Marketing Federation",
		Country: "IN",
		Website: "https://www.amul.com",
		LogoURL: "https://cdn.example.com/logos/amul.png",
		Status:  "active",
	},

	// Computer
	{
		Name:    "Kingston Technology",
		Country: "US",
		Website: "https://www.kingston.com",
		LogoURL: "https://cdn.example.com/logos/kingston.png",
		Status:  "active",
	},
}