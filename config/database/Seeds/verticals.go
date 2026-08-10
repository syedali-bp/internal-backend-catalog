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
        Code:        "construction",
        Name:        "Construction & Hardware",
        Description: "Building materials, cement, steel, plumbing, electrical",
        Icon:        "🏗️",
        SortOrder:   2,
        IsActive:    true,
    },
    {
        Code:        "computer",
        Name:        "Computers & IT",
        Description: "Laptops, desktops, components, peripherals, networking",
        Icon:        "💻",
        SortOrder:   3,
        IsActive:    true,
    },
    {
        Code:        "mobile",
        Name:        "Mobile & Tablets",
        Description: "Smartphones, feature phones, tablets, smartwatches",
        Icon:        "📱",
        SortOrder:   4,
        IsActive:    true,
    },
    {
        Code:        "electronics",
        Name:        "Consumer Electronics",
        Description: "TVs, audio, cameras, gaming consoles, home appliances",
        Icon:        "📺",
        SortOrder:   5,
        IsActive:    true,
    },
}