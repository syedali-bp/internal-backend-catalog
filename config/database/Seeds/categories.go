// database/seeds/categories.go
package seeds

import (
	"github.com/syeali-bp/go-practice/internal/catalog/models"
	"gorm.io/gorm"
)

// Category seed with parent-child hierarchy
func SeedCategories(db *gorm.DB, verticals map[string]string) error {
	// verticals map: {"mart": "uuid-1", "computer": "uuid-2"}

	// ==================== MART VERTICAL ====================
	// Level 0 (Root)
	beverages := models.Category{
		VerticalID: verticals["mart"],
		Name:       "Beverages",
		Slug:       "beverages",
		SortOrder:  1,
		IsActive:   true,
	}
	db.Create(&beverages)

	// Level 1
	carbonated := models.Category{
		VerticalID: verticals["mart"],
		ParentID:   &beverages.ID,
		Name:       "Carbonated Drinks",
		Slug:       "carbonated",
		SortOrder:  1,
		IsActive:   true,
	}
	db.Create(&carbonated)

	// Level 2
	cola := models.Category{
		VerticalID: verticals["mart"],
		ParentID:   &carbonated.ID,
		Name:       "Cola",
		Slug:       "cola",
		SortOrder:  1,
		IsActive:   true,
	}
	db.Create(&cola)

	// Dairy branch
	dairy := models.Category{
		VerticalID: verticals["mart"],
		Name:       "Dairy & Milk",
		Slug:       "dairy",
		SortOrder:  2,
		IsActive:   true,
	}
	db.Create(&dairy)

	milk := models.Category{
		VerticalID: verticals["mart"],
		ParentID:   &dairy.ID,
		Name:       "Milk",
		Slug:       "milk",
		SortOrder:  1,
		IsActive:   true,
	}
	db.Create(&milk)

	// ==================== COMPUTER VERTICAL ====================
	components := models.Category{
		VerticalID: verticals["computer"],
		Name:       "Computer Components",
		Slug:       "components",
		SortOrder:  1,
		IsActive:   true,
	}
	db.Create(&components)

	ram := models.Category{
		VerticalID: verticals["computer"],
		ParentID:   &components.ID,
		Name:       "RAM / Memory",
		Slug:       "ram",
		SortOrder:  1,
		IsActive:   true,
	}
	db.Create(&ram)

	return nil
}