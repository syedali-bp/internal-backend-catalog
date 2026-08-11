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
	if err := seedCategory(db, &beverages); err != nil {
		return err
	}

	// Level 1
	carbonated := models.Category{
		VerticalID: verticals["mart"],
		ParentID:   &beverages.ID,
		Name:       "Carbonated Drinks",
		Slug:       "carbonated",
		SortOrder:  1,
		IsActive:   true,
	}
	if err := seedCategory(db, &carbonated); err != nil {
		return err
	}

	// Level 2
	cola := models.Category{
		VerticalID: verticals["mart"],
		ParentID:   &carbonated.ID,
		Name:       "Cola",
		Slug:       "cola",
		SortOrder:  1,
		IsActive:   true,
	}
	if err := seedCategory(db, &cola); err != nil {
		return err
	}

	// Dairy branch
	dairy := models.Category{
		VerticalID: verticals["mart"],
		Name:       "Dairy & Milk",
		Slug:       "dairy",
		SortOrder:  2,
		IsActive:   true,
	}
	if err := seedCategory(db, &dairy); err != nil {
		return err
	}

	milk := models.Category{
		VerticalID: verticals["mart"],
		ParentID:   &dairy.ID,
		Name:       "Milk",
		Slug:       "milk",
		SortOrder:  1,
		IsActive:   true,
	}
	if err := seedCategory(db, &milk); err != nil {
		return err
	}

	// ==================== COMPUTER VERTICAL ====================
	components := models.Category{
		VerticalID: verticals["computer"],
		Name:       "Computer Components",
		Slug:       "components",
		SortOrder:  1,
		IsActive:   true,
	}
	if err := seedCategory(db, &components); err != nil {
		return err
	}

	ram := models.Category{
		VerticalID: verticals["computer"],
		ParentID:   &components.ID,
		Name:       "RAM / Memory",
		Slug:       "ram",
		SortOrder:  1,
		IsActive:   true,
	}
	if err := seedCategory(db, &ram); err != nil {
		return err
	}

	return nil
}

func seedCategory(db *gorm.DB, category *models.Category) error {
	query := db.Where("vertical_id = ? AND slug = ?", category.VerticalID, category.Slug)
	if category.ParentID == nil {
		query = query.Where("parent_id IS NULL")
	} else {
		query = query.Where("parent_id = ?", *category.ParentID)
	}

	return query.FirstOrCreate(category).Error
}
