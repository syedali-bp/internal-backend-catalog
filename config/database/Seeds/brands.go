// database/seeds/brands.go
package seeds

import (
	"github.com/syeali-bp/go-practice/internal/catalog/models"
	"gorm.io/gorm"
)

func SeedBrands(db *gorm.DB, manufacturers map[string]string, verticals map[string]string) error {
    // manufacturers map: {"Samsung Electronics": "uuid-1", ...}
    // verticals map: {"mobile": "uuid-v1", "mart": "uuid-v2", ...}

    brands := []models.Brand{
        // ====== MOBILE BRANDS ======
        {
            ManufacturerID: stringPtr(manufacturers["Samsung Electronics"]),
            Name:           "Samsung",
            NormalizedName: "samsung",
            Aliases:        []string{"SAMSUNG", "Samsung Mobile", "삼성"},
            LogoURL:        "https://cdn.example.com/brands/samsung.png",
            Verticals:      []string{"mobile", "computer", "electronics"},
            Status:         "active",
        },
        {
            ManufacturerID: stringPtr(manufacturers["Apple Inc."]),
            Name:           "Apple",
            NormalizedName: "apple",
            Aliases:        []string{"APPLE", "Apple Inc"},
            LogoURL:        "https://cdn.example.com/brands/apple.png",
            Verticals:      []string{"mobile", "computer"},
            Status:         "active",
        },
        {
            ManufacturerID: stringPtr(manufacturers["Xiaomi Corporation"]),
            Name:           "Xiaomi",
            NormalizedName: "xiaomi",
            Aliases:        []string{"MI", "Redmi", "Poco"},
            LogoURL:        "https://cdn.example.com/brands/xiaomi.png",
            Verticals:      []string{"mobile"},
            Status:         "active",
        },
        
        // ====== BEVERAGE BRANDS ======
        {
            ManufacturerID: stringPtr(manufacturers["The Coca-Cola Company"]),
            Name:           "Coca-Cola",
            NormalizedName: "coca cola",
            Aliases:        []string{"Coke", "Coca Cola", "Coca-Cola", "कोका कोला"},
            LogoURL:        "https://cdn.example.com/brands/cocacola.png",
            Verticals:      []string{"mart"},
            Status:         "active",
        },
        {
            ManufacturerID: stringPtr(manufacturers["The Coca-Cola Company"]),
            Name:           "Thums Up",
            NormalizedName: "thums up",
            Aliases:        []string{"Thumbs Up", "ThumsUp"},
            LogoURL:        "https://cdn.example.com/brands/thumsup.png",
            Verticals:      []string{"mart"},
            Status:         "active",
        },
        {
            ManufacturerID: stringPtr(manufacturers["PepsiCo Inc."]),
            Name:           "Pepsi",
            NormalizedName: "pepsi",
            Aliases:        []string{"PEPSI", "Pepsi Cola"},
            LogoURL:        "https://cdn.example.com/brands/pepsi.png",
            Verticals:      []string{"mart"},
            Status:         "active",
        },
        {
            ManufacturerID: stringPtr(manufacturers["PepsiCo Inc."]),
            Name:           "Mountain Dew",
            NormalizedName: "mountain dew",
            Aliases:        []string{"MTN Dew", "MtnDew"},
            LogoURL:        "https://cdn.example.com/brands/mountaindew.png",
            Verticals:      []string{"mart"},
            Status:         "active",
        },
        {
            ManufacturerID: stringPtr(manufacturers["Nestlé S.A."]),
            Name:           "Nescafé",
            NormalizedName: "nescafe",
            Aliases:        []string{"Nescafe", "NESCAFE"},
            LogoURL:        "https://cdn.example.com/brands/nescafe.png",
            Verticals:      []string{"mart"},
            Status:         "active",
        },
        
        // ====== DAIRY BRANDS ======
        {
            ManufacturerID: stringPtr(manufacturers["Gujarat Cooperative Milk Marketing Federation"]),
            Name:           "Amul",
            NormalizedName: "amul",
            Aliases:        []string{"AMUL", "Amul Dairy", "अमूल"},
            LogoURL:        "https://cdn.example.com/brands/amul.png",
            Verticals:      []string{"mart"},
            Status:         "active",
        },
        
        // ====== CONSTRUCTION BRANDS ======
        {
            ManufacturerID: stringPtr(manufacturers["Tata Steel Limited"]),
            Name:           "Tata Tiscon",
            NormalizedName: "tata tiscon",
            Aliases:        []string{"Tata Tiscon 550D", "Tiscon"},
            LogoURL:        "https://cdn.example.com/brands/tata-tiscon.png",
            Verticals:      []string{"construction"},
            Status:         "active",
        },
        {
            ManufacturerID: stringPtr(manufacturers["UltraTech Cement Limited"]),
            Name:           "UltraTech Cement",
            NormalizedName: "ultratech cement",
            Aliases:        []string{"UltraTech", "Ultratech Cement"},
            LogoURL:        "https://cdn.example.com/brands/ultratech.png",
            Verticals:      []string{"construction"},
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
        {
            ManufacturerID: stringPtr(manufacturers["Western Digital Corporation"]),
            Name:           "WD",
            NormalizedName: "wd",
            Aliases:        []string{"Western Digital", "WD Blue", "WD Black"},
            LogoURL:        "https://cdn.example.com/brands/wd.png",
            Verticals:      []string{"computer"},
            Status:         "active",
        },
        
        // ====== CONSTRUCTION - UNBRANDED HANDLING ======
        {
            // No manufacturer - local/unbranded goods
            ManufacturerID: nil,
            Name:           "Unbranded",
            NormalizedName: "unbranded",
            Aliases:        []string{"Local", "Generic", "No Brand"},
            LogoURL:        "",
            Verticals:      []string{"construction"},
            Status:         "active",
        },
    }

    return db.Create(&brands).Error
}

func stringPtr(s string) *string {
	return &s
}