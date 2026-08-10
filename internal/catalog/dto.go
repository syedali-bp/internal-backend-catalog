package catalog

// AddProductRequest DTO for adding a new product
type AddProductRequest struct {
	Name        string              `json:"name" binding:"required,min=1,max=255"`
	Description string              `json:"description" binding:"max=5000"`
	SKU         string              `json:"sku" binding:"required,min=1,max=100"`
	CategoryID  string              `json:"category_id" binding:"required"`
	Attributes  map[string]string   `json:"attributes" binding:"required"`
	Variants    []AddVariantRequest `json:"variants" binding:"required,min=1"`
	Barcodes    []AddBarcodeRequest `json:"barcodes" binding:"required,min=1"`
	CreatedBy   string              `json:"created_by" binding:"required"`
}

type AddVariantRequest struct {
	VariantName   string   `json:"variant_name" binding:"required,min=1,max=255"`
	VariantValues []string `json:"variant_values" binding:"required,min=1"`
	SKU           string   `json:"sku" binding:"required,min=1,max=100"`
	Quantity      int      `json:"quantity" binding:"required,min=0"`
}

type AddBarcodeRequest struct {
	Code      string  `json:"code" binding:"required,min=1"`
	Symbology string  `json:"symbology" binding:"required,oneof=EAN-13 EAN-8 Code128 Code39 QR UPC-A UPC-E"`
	VariantID *string `json:"variant_id"`
}

// AddProductResponse DTO for successful product creation
type AddProductResponse struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	SKU        string            `json:"sku"`
	CategoryID string            `json:"category_id"`
	Status     string            `json:"status"`
	Variants   []VariantResponse `json:"variants"`
	Barcodes   []BarcodeResponse `json:"barcodes"`
	Attributes map[string]string `json:"attributes"`
	CreatedAt  string            `json:"created_at"`
}

type VariantResponse struct {
	ID            string   `json:"id"`
	VariantName   string   `json:"variant_name"`
	VariantValues []string `json:"variant_values"`
	SKU           string   `json:"sku"`
	Quantity      int      `json:"quantity"`
}

type BarcodeResponse struct {
	ID        string  `json:"id"`
	Code      string  `json:"code"`
	Symbology string  `json:"symbology"`
	VariantID *string `json:"variant_id"`
}

// ErrorResponse for validation errors
type ErrorResponse struct {
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

// // GetProductAttributeValuesRequest for retrieving product attributes
// type GetProductAttributeValuesRequest struct {
// 	ProductID             *string `json:"product_id"`
// 	VariantID             *string `json:"variant_id"`
// 	AttributeID           *string `json:"attribute_id"`
// 	AttributeDefinitionID *string `json:"attribute_definition_id"`
// }

// type AttributeValueResponse struct {
// 	ID                    string                 `json:"id"`
// 	ProductID             string                 `json:"product_id"`
// 	VariantID             *string                `json:"variant_id"`
// 	AttributeDefinitionID string                 `json:"attribute_definition_id"`
// 	ValueText             *string                `json:"value_text"`
// 	ValueNumber           *float64               `json:"value_number"`
// 	ValueBool             *bool                  `json:"value_bool"`
// 	ValueJSON             map[string]interface{} `json:"value_json"`
// 	Source                string                 `json:"source"`
// 	CreatedAt             string                 `json:"created_at"`
// }

// type GetProductAttributeValuesResponse struct {
// 	Count      int                      `json:"count"`
// 	Attributes []AttributeValueResponse `json:"attributes"`
// }
