package user

import (
	"errors"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type Controller struct{
	service *Service
}
func NewController(service *Service)*Controller{
	return  &Controller{
		service:service,
	}
}
func(c *Controller)GetAllUsers(ctx *gin.Context){
	users,err:=c.service.GetAllUser()
	if err!=nil{
		log.Fatal("An error occured")
		return
	}
	ctx.JSON(200,users)
	
}

func (c *Controller)AddUser(ctx *gin.Context){
	var req UserRegisterRequest
	if err:=ctx.ShouldBindJSON(&req);err!=nil{
         ctx.JSON(500,gin.H{
			"error":err.Error(),
		 })
	}
	user,err:=c.service.AddUser(&req)
	if err!=nil{
		if errors.Is(err,ErrUserAlreadyRegistered){
			ctx.JSON(400,gin.H{
              "Message":"User is already exits",
			})
		}		
		return
	}



	ctx.JSON(200,gin.H{
		"message":"User add successfuly",
		"data":user,
	})
	
}
func(c *Controller)LoginUser(ctx *gin.Context){
	var req UserLoginRequest
	if err:=ctx.ShouldBindJSON(&req);err!=nil{
		ctx.JSON(400,gin.H{
			"error":err.Error(),
		})
		return
	}
	user,err:=c.service.LoginUser(&req)
	if err!=nil{
		if errors.Is(err,gorm.ErrRecordNotFound) || errors.Is(err,ErrInvalidCredentials){
			ctx.JSON(401,gin.H{
				"error":"Invalid email or password",
			})
			return
		}
		ctx.JSON(500,gin.H{
			"error":err.Error(),
		})
		return
	}
	ctx.JSON(200,gin.H{
		"message":"Login successful",
		"data":gin.H{
			"id":user.UserId,
			"name":user.UserName,
			"email":user.Email,
		},
	})

}