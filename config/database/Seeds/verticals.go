// database/seeds/verticals.go
package seeds

import "github.com/syeali-bp/go-practice/internal/catalog/models"


var DefaultVerticals = []models.Vertical{
	{
		Code:        "mart",
		Name:        "Grocery & FMCG",
		Description: "Supermarkets, kirana stores, daily essentials, packaged foods",
		Icon:        "🛒",
		SortOrder:   1,
		IsActive:    true,
	},
	{
		Code:        "computer",
		Name:        "Computers & IT",
		Description: "Laptops, desktops, components, peripherals, networking",
		Icon:        "💻",
		SortOrder:   2,
		IsActive:    true,
	},
}