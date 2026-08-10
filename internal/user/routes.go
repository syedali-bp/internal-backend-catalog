package user

import "github.com/gin-gonic/gin"

func RoutersRegister(
	router *gin.Engine,
	controller *Controller,
){
	router.GET("/users",controller.GetAllUsers)
	router.POST("/users/add",controller.AddUser)
	router.POST("/users/login",controller.LoginUser)
}
