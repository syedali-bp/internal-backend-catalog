// database/seeds/attributes.go
package seeds

import (
	"github.com/syeali-bp/go-practice/internal/catalog/models"
	"gorm.io/gorm"
)

func SeedAttributeDefinitions(db *gorm.DB, categories map[string]string) error {
	// categories map: {"cola": "uuid-cat1", "milk": "uuid-cat2", "ram": "uuid-cat3"}

	attributes := []models.AttributeDefinition{
		// ====== COLA ATTRIBUTES ======
		{
			CategoryID:    categories["cola"],
			Code:          "brand",
			Name:          "Brand",
			DataType:      "text",
			IsRequired:    true,
			IsVariantAxis: false,
			IsFilterable:  true,
			SortOrder:     1,
		},
		{
			CategoryID:    categories["cola"],
			Code:          "volume_ml",
			Name:          "Volume",
			DataType:      "select",
			Unit:          "ml",
			Options:       []string{"250", "500", "1000", "2000"},
			IsRequired:    true,
			IsVariantAxis: true,
			IsFilterable:  true,
			SortOrder:     2,
		},

		// ====== MILK ATTRIBUTES ======
		{
			CategoryID:    categories["milk"],
			Code:          "milk_type",
			Name:          "Milk Type",
			DataType:      "select",
			Options:       []string{"Cow", "Buffalo", "Mixed"},
			IsRequired:    true,
			IsVariantAxis: false,
			IsFilterable:  true,
			SortOrder:     1,
		},
		{
			CategoryID:    categories["milk"],
			Code:          "fat_percentage",
			Name:          "Fat %",
			DataType:      "number",
			Unit:          "%",
			IsRequired:    true,
			IsVariantAxis: false,
			IsFilterable:  true,
			SortOrder:     2,
		},
		{
			CategoryID:    categories["milk"],
			Code:          "volume_ml",
			Name:          "Volume",
			DataType:      "select",
			Unit:          "ml",
			Options:       []string{"500", "1000"},
			IsRequired:    true,
			IsVariantAxis: true,
			IsFilterable:  true,
			SortOrder:     3,
		},

		// ====== RAM ATTRIBUTES ======
		{
			CategoryID:    categories["ram"],
			Code:          "capacity_gb",
			Name:          "Capacity",
			DataType:      "select",
			Unit:          "GB",
			Options:       []string{"4", "8", "16", "32"},
			IsRequired:    true,
			IsVariantAxis: true,
			IsFilterable:  true,
			SortOrder:     1,
		},
		{
			CategoryID:    categories["ram"],
			Code:          "speed_mhz",
			Name:          "Speed",
			DataType:      "select",
			Unit:          "MHz",
			Options:       []string{"2400", "3000", "3200", "3600"},
			IsRequired:    true,
			IsVariantAxis: true,
			IsFilterable:  true,
			SortOrder:     2,
		},
	}

	for i := range attributes {
		// Attribute codes are unique within a category (enforced by the model
		// hook), which gives seeds a natural idempotency key.
		if err := db.Where("category_id = ? AND code = ?", attributes[i].CategoryID, attributes[i].Code).
			FirstOrCreate(&attributes[i]).Error; err != nil {
			return err
		}
	}

	return nil
}
