// database/migration.go
package database

import (
	"log"

	"github.com/syeali-bp/go-practice/internal/catalog/models"
	"gorm.io/gorm"
)

// RunMigrations auto-migrates all catalog tables
func RunMigrations(db *gorm.DB) error {
    log.Println("Running catalog migrations...")
    
    err := db.AutoMigrate(
        &models.Vertical{},
        &models.Category{},
        &models.AttributeDefinition{},
        &models.Manufacturer{},
        &models.Brand{},
        &models.Product{},
        &models.ProductVariant{},
        &models.Barcode{},
        &models.PackagingLevel{},
        &models.ProductAttributeValue{},
        &models.MediaAsset{},
    )
    
    if err != nil {
        return err
    }
    
    log.Println("✓ Catalog migrations completed")
    return nil
}
