package product

import "github.com/gin-gonic/gin"


func RoutersRegister(
	router *gin.Engine,
	controller *Controller,
){
	
	router.GET("/products",controller.GetAllProducts)
	router.POST("/products/add",controller.AddProduct)


}