package catalog

import (
	"errors"
	"log"
	"strings"
	"time"

	"github.com/syeali-bp/go-practice/internal/catalog/models"
	"gorm.io/gorm"
)

type Service struct {
	db *gorm.DB
}

func NewService(db *gorm.DB) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) GetAllVerticals() ([]models.Vertical, error) {
	var verticals []models.Vertical
	err := s.db.
		Where("is_active = ?", true).
		Order("sort_order ASC, name ASC").
		Find(&verticals).Error
	return verticals, err
}

func (s *Service) GetAllCategories() ([]models.Category, error) {
	var categories []models.Category
	err := s.db.
		Where("is_active = ?", true).
		Order("depth ASC, sort_order ASC, name ASC").
		Find(&categories).Error
	return categories, err
}

func (s *Service) GetAllManufacturers() ([]models.Manufacturer, error) {
	var manufacturers []models.Manufacturer
	err := s.db.
		Where("status = ?", "active").
		Order("name ASC").
		Find(&manufacturers).Error
	return manufacturers, err
}

func (s *Service) GetAllBrands() ([]models.Brand, error) {
	var brands []models.Brand
	err := s.db.
		Where("status = ?", "active").
		Order("name ASC").
		Find(&brands).Error
	return brands, err
}

func (s *Service) GetAllAttributeDefinitions() ([]models.AttributeDefinition, error) {
	var attributes []models.AttributeDefinition
	err := s.db.
		Order("category_id ASC, sort_order ASC, name ASC").
		Find(&attributes).Error
	return attributes, err
}
// var ErrorNotCategoryFoundByProductId = errors.New("No Category Found by this product id")
func (s *Service)GetCategoryByProductId(id string)([]models.Category,error){
	var category []models.Category
	err:=s.db.Where("vertical_id=?",id).Find(&category).Error
	if err!=nil{
		log.Printf("DB query failed: %v", err)
		return nil,err
	}
	return category,nil
}

func (s *Service)GetAttributesByCateogryId(id string)([]models.AttributeDefinition,error){
	var attribute_defination []models.AttributeDefinition
	err:=s.db.Where("category_id=?",id).Find(&attribute_defination).Error
	if err!=nil{
		log.Printf("DB query failed: %v", err)
		return nil,err
	}
	return attribute_defination,nil
}


// AddProductCatalog creates a new product with variants, attributes, and barcodes in a single transaction
func (s *Service) AddProductCatalog(req *AddProductRequest) (*AddProductResponse, error) {
	// Validate request
	if err := s.validateAddProductRequest(req); err != nil {
		return nil, err
	}

	// Execute in transaction
	var response *AddProductResponse
	err := s.db.Transaction(func(tx *gorm.DB) error {
		// Create product
		createdBy := req.CreatedBy
		product := &models.Product{
			CategoryID:  req.CategoryID,
			Name:        req.Name,
			Description: req.Description,
			Status:      "draft",
			CreatedBy:   &createdBy,
		}

		if err := tx.Create(product).Error; err != nil {
			return err
		}

		// Add product attributes
		for attrDefID, value := range req.Attributes {
			valueCopy := value
			attr := &models.ProductAttributeValue{
				ProductID:             product.ID,
				AttributeDefinitionID: attrDefID,
				ValueText:             &valueCopy,
				Source:                "manual",
			}
			if err := tx.Create(attr).Error; err != nil {
				return err
			}
		}

		// Add product variants
		variantMap := make(map[string]string) // SKU -> VariantID for barcode linking
		for _, variantReq := range req.Variants {
			variant := &models.ProductVariant{
				ProductID:  product.ID,
				Name:       variantReq.VariantName,
				SKUCode:    variantReq.SKU,
				Status:     "approved",
				NetContent: float64(variantReq.Quantity),
			}
			if err := tx.Create(variant).Error; err != nil {
				return err
			}
			variantMap[variantReq.SKU] = variant.ID
		}

		// Add barcodes
		for _, barcodeReq := range req.Barcodes {
			barcode := &models.Barcode{
				Value:     barcodeReq.Code,
				Symbology: barcodeReq.Symbology,
				IsPrimary: true,
				Source:    "manual",
				Status:    "active",
			}

			// If variant_id is provided, link to variant
			if barcodeReq.VariantID != nil {
				barcode.VariantID = *barcodeReq.VariantID
			}

			if err := tx.Create(barcode).Error; err != nil {
				return err
			}
		}

		// Build response
		response = &AddProductResponse{
			ID:         product.ID,
			Name:       product.Name,
			CategoryID: product.CategoryID,
			Status:     product.Status,
			CreatedAt:  product.CreatedAt.Format(time.RFC3339),
		}

		// Add variants to response
		for _, variantReq := range req.Variants {
			response.Variants = append(response.Variants, VariantResponse{
				ID:          variantMap[variantReq.SKU],
				VariantName: variantReq.VariantName,
				SKU:         variantReq.SKU,
				Quantity:    variantReq.Quantity,
			})
		}

		// Add barcodes to response
		for _, barcodeReq := range req.Barcodes {
			response.Barcodes = append(response.Barcodes, BarcodeResponse{
				Code:      barcodeReq.Code,
				Symbology: barcodeReq.Symbology,
				VariantID: barcodeReq.VariantID,
			})
		}

		// Add attributes to response
		response.Attributes = req.Attributes

		return nil
	})

	return response, err
}

// validateAddProductRequest validates the incoming add product request
func (s *Service) validateAddProductRequest(req *AddProductRequest) error {
	if req == nil {
		return errors.New("request cannot be nil")
	}

	// Validate basic fields
	if strings.TrimSpace(req.Name) == "" {
		return errors.New("product name is required")
	}

	if strings.TrimSpace(req.CategoryID) == "" {
		return errors.New("category_id is required")
	}

	if strings.TrimSpace(req.CreatedBy) == "" {
		return errors.New("created_by is required")
	}

	// Validate category exists
	var categoryCount int64
	if err := s.db.Model(&models.Category{}).
		Where("id = ? AND is_active = ?", req.CategoryID, true).
		Count(&categoryCount).Error; err != nil {
		return err
	}
	if categoryCount == 0 {
		return errors.New("specified category does not exist or is inactive")
	}

	// Validate attributes are provided
	if len(req.Attributes) == 0 {
		return errors.New("at least one attribute is required")
	}

	// Validate all attribute definition IDs exist
	for attrDefID := range req.Attributes {
		var attrCount int64
		if err := s.db.Model(&models.AttributeDefinition{}).
			Where("id = ?", attrDefID).
			Count(&attrCount).Error; err != nil {
			return err
		}
		if attrCount == 0 {
			return errors.New("attribute definition ID '" + attrDefID + "' does not exist")
		}
	}

	// Validate variants
	if len(req.Variants) == 0 {
		return errors.New("at least one variant is required")
	}

	skuMap := make(map[string]bool)
	for _, variant := range req.Variants {
		if strings.TrimSpace(variant.VariantName) == "" {
			return errors.New("variant name is required for all variants")
		}

		if strings.TrimSpace(variant.SKU) == "" {
			return errors.New("variant SKU is required for all variants")
		}

		if len(variant.VariantValues) == 0 {
			return errors.New("variant values are required for all variants")
		}

		if variant.Quantity < 0 {
			return errors.New("variant quantity cannot be negative")
		}

		// Check for duplicate variant SKUs within the request
		if skuMap[variant.SKU] {
			return errors.New("duplicate variant SKU found: " + variant.SKU)
		}
		skuMap[variant.SKU] = true

		// Check if variant SKU is unique in database
		var variantSkuCount int64
		if err := s.db.Model(&models.ProductVariant{}).
			Where("sku = ?", variant.SKU).
			Count(&variantSkuCount).Error; err != nil {
			return err
		}
		if variantSkuCount > 0 {
			return errors.New("variant SKU '" + variant.SKU + "' already exists")
		}
	}

	// Validate barcodes
	if len(req.Barcodes) == 0 {
		return errors.New("at least one barcode is required")
	}

	barcodeCodeMap := make(map[string]bool)
	validSymbologies := map[string]bool{
		"ean13": true, "ean8": true, "upca": true, "upce": true,
		"itf14": true, "code128": true, "qr": true, "datamatrix": true, "other": true,
	}

	for _, barcode := range req.Barcodes {
		if strings.TrimSpace(barcode.Code) == "" {
			return errors.New("barcode code is required for all barcodes")
		}

		if strings.TrimSpace(barcode.Symbology) == "" {
			return errors.New("barcode symbology is required for all barcodes")
		}

		if !validSymbologies[barcode.Symbology] {
			return errors.New("invalid barcode symbology: " + barcode.Symbology)
		}

		// Check for duplicate barcode codes
		if barcodeCodeMap[barcode.Code] {
			return errors.New("duplicate barcode code found: " + barcode.Code)
		}
		barcodeCodeMap[barcode.Code] = true

		// Check if barcode code is unique in database
		var barcodeCount int64
		if err := s.db.Model(&models.Barcode{}).
			Where("code = ?", barcode.Code).
			Count(&barcodeCount).Error; err != nil {
			return err
		}
		if barcodeCount > 0 {
			return errors.New("barcode code '" + barcode.Code + "' already exists")
		}

		// If variant_id is provided, validate it exists (optional)
		if barcode.VariantID != nil && *barcode.VariantID != "" {
			var variantCount int64
			if err := s.db.Model(&models.ProductVariant{}).
				Where("id = ?", *barcode.VariantID).
				Count(&variantCount).Error; err != nil {
				return err
			}
			if variantCount == 0 {
				return errors.New("variant ID '" + *barcode.VariantID + "' does not exist")
			}
		}
	}

	return nil
}

// // GetProductAttributeValues retrieves product attributes with flexible filtering
// func (s *Service) GetProductAttributeValues(req *GetProductAttributeValuesRequest) ([]models.ProductAttributeValue, error) {
// 	if req == nil {
// 		return nil, errors.New("request cannot be nil")
// 	}

// 	attributeDefinitionID := req.AttributeDefinitionID
// 	if attributeDefinitionID == nil || strings.TrimSpace(*attributeDefinitionID) == "" {
// 		attributeDefinitionID = req.AttributeID
// 	}

// 	if (req.ProductID == nil || strings.TrimSpace(*req.ProductID) == "") &&
// 		(req.VariantID == nil || strings.TrimSpace(*req.VariantID) == "") &&
// 		(attributeDefinitionID == nil || strings.TrimSpace(*attributeDefinitionID) == "") {
// 		return nil, errors.New("product_id, variant_id, or attribute_definition_id is required")
// 	}

// 	var attributes []models.ProductAttributeValue
// 	query := s.db.Model(&models.ProductAttributeValue{})

// 	if req.ProductID != nil && strings.TrimSpace(*req.ProductID) != "" {
// 		query = query.Where("product_id = ?", *req.ProductID)
// 	}

// 	if req.VariantID != nil && strings.TrimSpace(*req.VariantID) != "" {
// 		query = query.Where("variant_id = ?", *req.VariantID)
// 	}

// 	if attributeDefinitionID != nil && strings.TrimSpace(*attributeDefinitionID) != "" {
// 		query = query.Where("attribute_definition_id = ?", *attributeDefinitionID)
// 	}

// 	if err := query.Order("created_at DESC").Find(&attributes).Error; err != nil {
// 		return nil, err
// 	}

// 	return attributes, nil
// }
