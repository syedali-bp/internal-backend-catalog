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
