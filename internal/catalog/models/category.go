// models/category.go
package models

import (
    "errors"
    "strings"
    "gorm.io/gorm"
)

type Category struct {
    UUIDBaseModel
    VerticalID  string  `gorm:"type:uuid;index;not null" json:"vertical_id"`
    ParentID    *string `gorm:"type:uuid;index" json:"parent_id"` // nullable, self-referencing
    Name        string  `gorm:"type:varchar(200);not null" json:"name"`
    Slug        string  `gorm:"type:varchar(200);not null" json:"slug"`
    Path        string  `gorm:"type:text;index" json:"path"` // materialized path
    Depth       int     `gorm:"type:int;default:0;index" json:"depth"`
    Description string  `gorm:"type:text" json:"description"`
    ImageURL    string  `gorm:"type:varchar(500)" json:"image_url"`
    SortOrder   int     `gorm:"type:int;default:0" json:"sort_order"`
    IsActive    bool    `gorm:"type:boolean;default:true" json:"is_active"`
    
    // Relationships
    Vertical  *Vertical   `gorm:"foreignKey:VerticalID" json:"vertical,omitempty"`
    Parent    *Category   `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
    Children  []Category  `gorm:"foreignKey:ParentID" json:"children,omitempty"`
    
    // Attribute definitions attached to this category
    AttributeDefinitions []AttributeDefinition `gorm:"foreignKey:CategoryID" json:"attribute_definitions,omitempty"`
}

func (Category) TableName() string {
    return "catalog_categories"
}

// BeforeCreate auto-generates path from parent slug chain
func (c *Category) BeforeCreate(tx *gorm.DB) error {
    // Generate UUID
    if c.ID == "" {
        c.ID = GenerateUUID()
    }
    
    // Set depth and path based on parent
    if c.ParentID != nil && *c.ParentID != "" {
        var parent Category
        if err := tx.First(&parent, "id = ?", c.ParentID).Error; err != nil {
            return errors.New("parent category not found")
        }
        c.Depth = parent.Depth + 1
        c.Path = parent.Path + "/" + c.Slug
    } else {
        // Root category of a vertical
        c.Depth = 0
        c.Path = c.Slug
    }
    
    // Ensure unique slug within same parent
    var count int64
    if c.ParentID != nil {
        tx.Model(&Category{}).
            Where("parent_id = ? AND slug = ? AND id != ?", c.ParentID, c.Slug, c.ID).
            Count(&count)
    } else {
        tx.Model(&Category{}).
            Where("vertical_id = ? AND parent_id IS NULL AND slug = ? AND id != ?", c.VerticalID, c.Slug, c.ID).
            Count(&count)
    }
    if count > 0 {
        return errors.New("slug must be unique within same parent")
    }
    
    return nil
}

// GetAncestors returns all parent categories up to root
func (c *Category) GetAncestors(db *gorm.DB) ([]Category, error) {
    var ancestors []Category
    if c.Path == "" {
        return ancestors, nil
    }
    
    slugs := splitPath(c.Path)
    err := db.Where("slug IN ?", slugs).
        Order("depth ASC").
        Find(&ancestors).Error
    return ancestors, err
}

func splitPath(path string) []string {
	if path == "" {
		return []string{}
	}
	return strings.Split(path, "/")
}