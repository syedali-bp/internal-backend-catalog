// models/vertical.go
package models

import "gorm.io/gorm"

type Vertical struct {
    UUIDBaseModel
    Code        string `gorm:"type:varchar(50);uniqueIndex;not null" json:"code"`
    Name        string `gorm:"type:varchar(100);not null" json:"name"`
    Description string `gorm:"type:text" json:"description"`
    Icon        string `gorm:"type:varchar(50)" json:"icon"`
    SortOrder   int    `gorm:"type:int;default:0" json:"sort_order"`
    IsActive    bool   `gorm:"type:boolean;default:true" json:"is_active"`
    
    // Relationships
    Categories []Category `gorm:"foreignKey:VerticalID" json:"categories,omitempty"`
}

func (Vertical) TableName() string {
    return "catalog_verticals"
}

// AfterCreate seeder ke liye hook (optional)
func (v *Vertical) AfterCreate(tx *gorm.DB) error {
    // Can add audit log here if needed
    return nil
}