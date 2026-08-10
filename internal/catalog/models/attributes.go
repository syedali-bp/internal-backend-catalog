// models/attribute.go
package models

import (
	"errors"

	"gorm.io/gorm"
)

type AttributeDefinition struct {
    UUIDBaseModel
    CategoryID    string      `gorm:"type:uuid;index;not null" json:"category_id"`
    Code          string      `gorm:"type:varchar(100);not null" json:"code"`
    Name          string      `gorm:"type:varchar(200);not null" json:"name"`
    DataType      string      `gorm:"type:varchar(50);not null" json:"data_type"` // text, number, boolean, select, multi_select, dimension, date
    Unit          string      `gorm:"type:varchar(50)" json:"unit"` // GB, mm, kg, W
    Options       StringArray `gorm:"type:jsonb" json:"options"` // for select/multi_select
    IsRequired    bool        `gorm:"type:boolean;default:false" json:"is_required"`
    IsVariantAxis bool        `gorm:"type:boolean;default:false" json:"is_variant_axis"`
    IsFilterable  bool        `gorm:"type:boolean;default:false" json:"is_filterable"`
    SortOrder     int         `gorm:"type:int;default:0" json:"sort_order"`
    
    // Relationships
    Category *Category `gorm:"foreignKey:CategoryID" json:"category,omitempty"`

    // Values using this definition
    // TODO: Uncomment once ProductAttributeValue table is created
    // Values []ProductAttributeValue `gorm:"foreignKey:AttributeDefinitionID" json:"values,omitempty"`
}

func (AttributeDefinition) TableName() string {
    return "catalog_attribute_definitions"
}

// BeforeCreate validate and generate UUID
func (ad *AttributeDefinition) BeforeCreate(tx *gorm.DB) error {
    if ad.ID == "" {
        ad.ID = GenerateUUID()
    }
    
    // Validate data_type
    validTypes := map[string]bool{
        "text": true, "number": true, "boolean": true,
        "select": true, "multi_select": true, "dimension": true, "date": true,
    }
    if !validTypes[ad.DataType] {
        return errors.New("invalid data_type")
    }
    
    // Validate code uniqueness within category
    var count int64
    tx.Model(&AttributeDefinition{}).
        Where("category_id = ? AND code = ?", ad.CategoryID, ad.Code).
        Count(&count)
    if count > 0 {
        return errors.New("attribute code must be unique within category")
    }
    
    return nil
}