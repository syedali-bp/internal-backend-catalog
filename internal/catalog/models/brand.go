// models/brand.go
package models

import (
	"strings"

	"gorm.io/gorm"
)

type Brand struct {
    UUIDBaseModel
    ManufacturerID *string     `gorm:"type:uuid;index" json:"manufacturer_id"` // nullable
    Name           string      `gorm:"type:varchar(200);index;not null" json:"name"`
    NormalizedName string      `gorm:"type:varchar(200);uniqueIndex;not null" json:"normalized_name"`
    Aliases        StringArray `gorm:"type:jsonb" json:"aliases"` // ["Coca Cola", "Coca-Cola"]
    LogoURL        string      `gorm:"type:varchar(500)" json:"logo_url"`
    Verticals      StringArray `gorm:"type:jsonb" json:"verticals"` // ["mart", "beverages"]
    Status         string      `gorm:"type:varchar(20);default:'pending_review';index" json:"status"` // active, merged, pending_review
    MergedIntoID   *string     `gorm:"type:uuid;index" json:"merged_into_id"`
    
    // Relationships
    Manufacturer *Manufacturer `gorm:"foreignKey:ManufacturerID" json:"manufacturer,omitempty"`
    MergedInto   *Brand        `gorm:"foreignKey:MergedIntoID" json:"merged_into,omitempty"`
}

func (Brand) TableName() string {
    return "catalog_brands"
}

// BeforeCreate auto-normalize name and generate UUID
func (b *Brand) BeforeCreate(tx *gorm.DB) error {
    if b.ID == "" {
        b.ID = GenerateUUID()
    }
    
    // Auto-normalize: lowercase, trim spaces
    if b.NormalizedName == "" && b.Name != "" {
        b.NormalizedName = normalizeBrandName(b.Name)
    }
    
    // Validate status
    validStatuses := map[string]bool{
        "active": true, "merged": true, "pending_review": true,
    }
    if !validStatuses[b.Status] {
        b.Status = "pending_review"
    }
    
    return nil
}

// Helper: normalize brand name
func normalizeBrandName(name string) string {
    // Remove extra spaces, lowercase
    return strings.ToLower(strings.TrimSpace(name))
}