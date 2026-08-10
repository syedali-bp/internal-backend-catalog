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
	}
}
