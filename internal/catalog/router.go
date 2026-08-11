package catalog

import "github.com/gin-gonic/gin"

func RegisterRouter(router *gin.Engine, controller *Controller) {
	catalog := router.Group("/api/catalog")
	{
		catalog.GET("/verticals", controller.GetVerticals)
		catalog.GET("/categories", controller.GetCategories)
		catalog.GET("/manufacturers", controller.GetManufacturers)
		catalog.GET("/brands", controller.GetBrands)
		catalog.GET("/attributes", controller.GetAttributeDefinitions)
		catalog.GET("/categories/:vertical_id", controller.GetCategoryByProductId)
		catalog.GET("/attributes/:category_id",controller.GetAttributesDefinationByCategoryId)
		// catalog.POST("/product-attributes/search", controller.GetProductAttributes)

		// Product management
		catalog.POST("/products", controller.AddProduct)
		// catalog.POST("/products/attributes", controller.GetProductAttributes)
	}
}
