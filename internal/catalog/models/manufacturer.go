// models/manufacturer.go
package models

import "gorm.io/gorm"

type Manufacturer struct {
    UUIDBaseModel
    Name         string  `gorm:"type:varchar(200);uniqueIndex;not null" json:"name"`
    Country      string  `gorm:"type:varchar(3)" json:"country"` // ISO code
    Website      string  `gorm:"type:varchar(500)" json:"website"`
    LogoURL      string  `gorm:"type:varchar(500)" json:"logo_url"`
    Status       string  `gorm:"type:varchar(20);default:'pending_review';index" json:"status"` // active, merged, pending_review
    MergedIntoID *string `gorm:"type:uuid;index" json:"merged_into_id"`
    
    // Relationships
    MergedInto *Manufacturer `gorm:"foreignKey:MergedIntoID" json:"merged_into,omitempty"`
    Brands     []Brand       `gorm:"foreignKey:ManufacturerID" json:"brands,omitempty"`
}

func (Manufacturer) TableName() string {
    return "catalog_manufacturers"
}

// BeforeCreate validate and generate UUID
func (m *Manufacturer) BeforeCreate(tx *gorm.DB) error {
    if m.ID == "" {
        m.ID = GenerateUUID()
    }
    
    // Validate status
    validStatuses := map[string]bool{
        "active": true, "merged": true, "pending_review": true,
    }
    if !validStatuses[m.Status] {
        m.Status = "pending_review"
    }
    
    return nil
}

// MarkAsMerged merges this manufacturer into another
func (m *Manufacturer) MarkAsMerged(db *gorm.DB, targetID string) error {
    return db.Transaction(func(tx *gorm.DB) error {
        // Update this manufacturer
        if err := tx.Model(m).Updates(map[string]interface{}{
            "status":          "merged",
            "merged_into_id": targetID,
        }).Error; err != nil {
            return err
        }
        
        // Update all brands pointing to this manufacturer
        return tx.Model(&Brand{}).
            Where("manufacturer_id = ?", m.ID).
            Update("manufacturer_id", targetID).Error
    })
}