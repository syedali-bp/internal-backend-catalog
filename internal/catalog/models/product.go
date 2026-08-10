package models

import "gorm.io/gorm"

// ============================================
// Product - Master catalog record
// ============================================
type Product struct {
	UUIDBaseModel
	VerticalID       string  `gorm:"type:uuid;index" json:"vertical_id"`
	CategoryID       string  `gorm:"type:uuid;index" json:"category_id"`
	BrandID          *string `gorm:"type:uuid;index" json:"brand_id"`
	Name             string  `gorm:"index" json:"name"`
	NormalizedName   string  `json:"normalized_name"`
	ModelNumber      string  `json:"model_number"`
	Description      string  `gorm:"type:text" json:"description"`
	ShortDescription string  `json:"short_description"`
	Specs            JSONMap `gorm:"type:jsonb" json:"specs"`
	Tags             StringArray `gorm:"type:text[]" json:"tags"`
	DefaultUOM       string  `json:"default_uom"`
	CountryOfOrigin  string  `json:"country_of_origin"`
	Status           string  `json:"status"` // draft, pending_review, approved, rejected, archived, merged
	MergedIntoID     *string `gorm:"type:uuid" json:"merged_into_id"`
	QualityScore     int     `json:"quality_score"` // 0-100
	PrimaryMediaID   *string `gorm:"type:uuid" json:"primary_media_id"`
	CreatedBy        *string `gorm:"type:uuid" json:"created_by"`
	ApprovedBy       *string `gorm:"type:uuid" json:"approved_by"`
	ApprovedAt       *string `json:"approved_at"`
	DeletedAt        gorm.DeletedAt `gorm:"index" json:"deleted_at"`

	// Relationships
	Vertical   *Vertical   `gorm:"foreignKey:VerticalID" json:"vertical,omitempty"`
	Category   *Category   `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Brand      *Brand      `gorm:"foreignKey:BrandID" json:"brand,omitempty"`
	Variants   []ProductVariant `gorm:"foreignKey:ProductID" json:"variants,omitempty"`
	Attributes []ProductAttributeValue `gorm:"foreignKey:ProductID" json:"attributes,omitempty"`
	MediaAssets []MediaAsset `gorm:"foreignKey:ProductID" json:"media_assets,omitempty"`
}

func (p *Product) TableName() string {
	return "catalog_products"
}

// ============================================
// ProductVariant - Sellable versions
// ============================================
type ProductVariant struct {
	UUIDBaseModel
	ProductID    string  `gorm:"type:uuid;index" json:"product_id"`
	Name         string  `json:"name"`
	SKUCode      string  `gorm:"uniqueIndex" json:"sku_code"`
	VariantAxes  JSONMap `gorm:"type:jsonb" json:"variant_axes"`
	IsDefault    bool    `json:"is_default"`
	Status       string  `json:"status"` // draft, pending_review, approved, archived, merged
	MergedIntoID *string `gorm:"type:uuid" json:"merged_into_id"`
	NetContent   float64 `json:"net_content"`
	NetContentUnit string `json:"net_content_unit"` // ml, g, pcs

	// Relationships
	Product         *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Barcodes        []Barcode `gorm:"foreignKey:VariantID" json:"barcodes,omitempty"`
	PackagingLevels []PackagingLevel `gorm:"foreignKey:VariantID" json:"packaging_levels,omitempty"`
	Attributes      []ProductAttributeValue `gorm:"foreignKey:VariantID" json:"attributes,omitempty"`
	MediaAssets     []MediaAsset `gorm:"foreignKey:VariantID" json:"media_assets,omitempty"`
}

func (pv *ProductVariant) TableName() string {
	return "catalog_product_variants"
}

// ============================================
// Barcode - Product/variant barcodes
// ============================================
type Barcode struct {
	UUIDBaseModel
	VariantID           string  `gorm:"type:uuid;index" json:"variant_id"`
	Value               string  `gorm:"uniqueIndex" json:"value"`
	Symbology           string  `json:"symbology"` // ean13, ean8, upca, upce, itf14, code128, qr, datamatrix, other
	PackagingLevelID    *string `gorm:"type:uuid" json:"packaging_level_id"`
	IsPrimary           bool    `json:"is_primary"`
	Source              string  `json:"source"` // field_scan, manual, import
	VerifiedScanCount   int     `json:"verified_scan_count"`
	Status              string  `json:"status"` // active, suspect, retired

	// Relationships
	Variant        *ProductVariant `gorm:"foreignKey:VariantID" json:"variant,omitempty"`
	PackagingLevel *PackagingLevel `gorm:"foreignKey:PackagingLevelID" json:"packaging_level,omitempty"`
}

func (b *Barcode) TableName() string {
	return "catalog_barcodes"
}

// ============================================
// PackagingLevel - Packaging hierarchy
// ============================================
type PackagingLevel struct {
	UUIDBaseModel
	VariantID       string  `gorm:"type:uuid;index" json:"variant_id"`
	Level           string  `json:"level"` // unit, inner_pack, case, pallet
	QuantityOfParent int     `json:"quantity_of_parent"`
	Description     string  `json:"description"`
	GrossWeight     float64 `json:"gross_weight"`
	WeightUnit      string  `json:"weight_unit"`
	Dimensions      JSONMap `gorm:"type:jsonb" json:"dimensions"`

	// Relationships
	Variant *ProductVariant `gorm:"foreignKey:VariantID" json:"variant,omitempty"`
	Barcodes []Barcode `gorm:"foreignKey:PackagingLevelID" json:"barcodes,omitempty"`
}

func (pl *PackagingLevel) TableName() string {
	return "catalog_packaging_levels"
}

// ============================================
// ProductAttributeValue - EAV values
// ============================================
type ProductAttributeValue struct {
	UUIDBaseModel
	ProductID             string  `gorm:"type:uuid;index" json:"product_id"`
	VariantID             *string `gorm:"type:uuid" json:"variant_id"`
	AttributeDefinitionID string  `gorm:"type:uuid;index" json:"attribute_definition_id"`
	ValueText             *string `json:"value_text"`
	ValueNumber           *float64 `json:"value_number"`
	ValueBool             *bool   `json:"value_bool"`
	ValueJSON             JSONMap `gorm:"type:jsonb" json:"value_json"`
	Source                string  `json:"source"` // collector, moderator, import, ai_extracted

	// Relationships
	Product            *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Variant            *ProductVariant `gorm:"foreignKey:VariantID" json:"variant,omitempty"`
	AttributeDefinition *AttributeDefinition `gorm:"foreignKey:AttributeDefinitionID" json:"attribute_definition,omitempty"`
}

func (pav *ProductAttributeValue) TableName() string {
	return "catalog_product_attribute_values"
}

// ============================================
// MediaAsset - Product/variant media
// ============================================
type MediaAsset struct {
	UUIDBaseModel
	ProductID                string  `gorm:"type:uuid;index" json:"product_id"`
	VariantID                *string `gorm:"type:uuid" json:"variant_id"`
	Kind                     string  `json:"kind"` // photo_front, photo_back, photo_side, photo_label, photo_nutrition, photo_barcode, photo_packaging, photo_in_store, manual_pdf, other
	StorageKey               string  `json:"storage_key"`
	PublicURL                string  `json:"public_url"`
	MimeType                 string  `json:"mime_type"`
	FileSize                 int64   `json:"file_size"`
	Width                    int     `json:"width"`
	Height                   int     `json:"height"`
	ContentHash              string  `gorm:"index" json:"content_hash"` // SHA-256
	SortOrder                int     `json:"sort_order"`
	Status                   string  `json:"status"` // active, rejected, archived
	SourceSubmissionMediaID  *string `gorm:"type:uuid" json:"source_submission_media_id"`

	// Relationships
	Product *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Variant *ProductVariant `gorm:"foreignKey:VariantID" json:"variant,omitempty"`
}

func (ma *MediaAsset) TableName() string {
	return "catalog_media_assets"
}
