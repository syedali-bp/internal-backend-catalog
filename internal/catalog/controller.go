package catalog

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{
		service: service,
	}
}

func (c *Controller) GetVerticals(ctx *gin.Context) {
	verticals, err := c.service.GetAllVerticals()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": verticals})
}

func (c *Controller) GetCategories(ctx *gin.Context) {
	categories, err := c.service.GetAllCategories()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": categories})
}

func (c *Controller) GetManufacturers(ctx *gin.Context) {
	manufacturers, err := c.service.GetAllManufacturers()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": manufacturers})
}

func (c *Controller) GetBrands(ctx *gin.Context) {
	brands, err := c.service.GetAllBrands()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": brands})
}

func (c *Controller) GetAttributeDefinitions(ctx *gin.Context) {
	attributes, err := c.service.GetAllAttributeDefinitions()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": attributes})
}
func (c *Controller) GetCategoryByProductId(ctx *gin.Context) {
	id := ctx.Param("vertical_id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "vertical_id is required"})
		return
	}

	categories, err := c.service.GetCategoryByProductId(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve categories"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": categories})
}

func (c *Controller) GetAttributesDefinationByCategoryId(ctx *gin.Context) {
	id := ctx.Param("category_id")
	if id == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "category_id is required"})
		return
	}

	attributes_defination, err := c.service.GetAttributesByCateogryId(id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve categories"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"data": attributes_defination})
}
func (c *Controller) AddProduct(ctx *gin.Context) {
	var req AddProductRequest

	// Bind and validate request
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request",
			"details": err.Error(),
		})
		return
	}

	// Call service to add product
	response, err := c.service.AddProductCatalog(&req)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Product created successfully",
		"data":    response,
	})
}

// func (c *Controller) GetProductAttributes(ctx *gin.Context) {
// 	var req GetProductAttributeValuesRequest

// 	// Bind and validate request
// 	if err := ctx.ShouldBindJSON(&req); err != nil {
// 		ctx.JSON(http.StatusBadRequest, gin.H{
// 			"error":   "Invalid request",
// 			"details": err.Error(),
// 		})
// 		return
// 	}

// 	// Call service to get attributes
// 	attributes, err := c.service.GetProductAttributeValues(&req)
// 	if err != nil {
// 		ctx.JSON(http.StatusBadRequest, gin.H{
// 			"error": err.Error(),
// 		})
// 		return
// 	}

// 	// Build response
// 	response := GetProductAttributeValuesResponse{
// 		Count:      len(attributes),
// 		Attributes: make([]AttributeValueResponse, 0),
// 	}

// 	for _, attr := range attributes {
// 		response.Attributes = append(response.Attributes, AttributeValueResponse{
// 			ID:                    attr.ID,
// 			ProductID:             attr.ProductID,
// 			VariantID:             attr.VariantID,
// 			AttributeDefinitionID: attr.AttributeDefinitionID,
// 			ValueText:             attr.ValueText,
// 			ValueNumber:           attr.ValueNumber,
// 			ValueBool:             attr.ValueBool,
// 			ValueJSON:             attr.ValueJSON,
// 			Source:                attr.Source,
// 			CreatedAt:             attr.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
// 		})
// 	}

// 	ctx.JSON(http.StatusOK, gin.H{
// 		"data": response,
// 	})
// }
