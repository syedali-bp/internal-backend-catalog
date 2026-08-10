// database/seeds/categories.go
package seeds

import (
	"github.com/syeali-bp/go-practice/internal/catalog/models"
	"gorm.io/gorm"
)

// Category seed with parent-child hierarchy
func SeedCategories(db *gorm.DB, verticals map[string]string) error {
    // verticals map: {"mart": "uuid-1", "construction": "uuid-2", ...}
    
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
    
    lemon := models.Category{
        VerticalID: verticals["mart"],
        ParentID:   &carbonated.ID,
        Name:       "Lemon-Lime",
        Slug:       "lemon-lime",
        SortOrder:  2,
        IsActive:   true,
    }
    db.Create(&lemon)
    
    // Level 1 (another branch)
    juices := models.Category{
        VerticalID: verticals["mart"],
        ParentID:   &beverages.ID,
        Name:       "Juices & Nectars",
        Slug:       "juices",
        SortOrder:  2,
        IsActive:   true,
    }
    db.Create(&juices)
    
    // Level 2
    packagedJuice := models.Category{
        VerticalID: verticals["mart"],
        ParentID:   &juices.ID,
        Name:       "Packaged Juice",
        Slug:       "packaged-juice",
        SortOrder:  1,
        IsActive:   true,
    }
    db.Create(&packagedJuice)
    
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
    
    cheese := models.Category{
        VerticalID: verticals["mart"],
        ParentID:   &dairy.ID,
        Name:       "Cheese",
        Slug:       "cheese",
        SortOrder:  2,
        IsActive:   true,
    }
    db.Create(&cheese)
    
    // ==================== CONSTRUCTION VERTICAL ====================
    steel := models.Category{
        VerticalID: verticals["construction"],
        Name:       "Steel & Metals",
        Slug:       "steel-metals",
        SortOrder:  1,
        IsActive:   true,
    }
    db.Create(&steel)
    
    tmtBars := models.Category{
        VerticalID: verticals["construction"],
        ParentID:   &steel.ID,
        Name:       "TMT Bars",
        Slug:       "tmt-bars",
        SortOrder:  1,
        IsActive:   true,
    }
    db.Create(&tmtBars)
    
    cement := models.Category{
        VerticalID: verticals["construction"],
        Name:       "Cement & Concrete",
        Slug:       "cement",
        SortOrder:  2,
        IsActive:   true,
    }
    db.Create(&cement)
    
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
    
    storage := models.Category{
        VerticalID: verticals["computer"],
        ParentID:   &components.ID,
        Name:       "Storage / SSD",
        Slug:       "storage",
        SortOrder:  2,
        IsActive:   true,
    }
    db.Create(&storage)
    
    laptops := models.Category{
        VerticalID: verticals["computer"],
        Name:       "Laptops",
        Slug:       "laptops",
        SortOrder:  2,
        IsActive:   true,
    }
    db.Create(&laptops)
    
    // ==================== MOBILE VERTICAL ====================
    smartphones := models.Category{
        VerticalID: verticals["mobile"],
        Name:       "Smartphones",
        Slug:       "smartphones",
        SortOrder:  1,
        IsActive:   true,
    }
    db.Create(&smartphones)
    
    accessories := models.Category{
        VerticalID: verticals["mobile"],
        Name:       "Accessories",
        Slug:       "accessories",
        SortOrder:  2,
        IsActive:   true,
    }
    db.Create(&accessories)
    
    cases := models.Category{
        VerticalID: verticals["mobile"],
        ParentID:   &accessories.ID,
        Name:       "Cases & Covers",
        Slug:       "cases",
        SortOrder:  1,
        IsActive:   true,
    }
    db.Create(&cases)
    
    chargers := models.Category{
        VerticalID: verticals["mobile"],
        ParentID:   &accessories.ID,
        Name:       "Chargers & Cables",
        Slug:       "chargers",
        SortOrder:  2,
        IsActive:   true,
    }
    db.Create(&chargers)
    
    return nil
}