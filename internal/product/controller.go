package product

import "github.com/gin-gonic/gin"

type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{
		service: service,
	}
}

func (c *Controller) GetAllProducts(ctx *gin.Context) {
	product, err := c.service.GetProducts()
	if err != nil {
		ctx.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}
	ctx.JSON(200, product)
}

func (c *Controller)AddProduct(ctx*gin.Context){
	var product Product
	if err:=ctx.ShouldBindJSON(&product);err!=nil{
		ctx.JSON(500,gin.H{
			"err":err.Error(),
		})
		return
	}
	err:=c.service.AddProductDetails(&product)
	if err != nil {

		ctx.JSON(500, gin.H{
			"error": err.Error(),
		})

		return
	}
	ctx.JSON(200,gin.H{
		"message":"product add successfuly",
		"data":product,
	})
}