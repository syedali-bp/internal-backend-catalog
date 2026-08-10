package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/syeali-bp/go-practice/config/database"
	"github.com/syeali-bp/go-practice/config/database/Seeds"
	"github.com/syeali-bp/go-practice/internal/catalog"
	"github.com/syeali-bp/go-practice/internal/user"
)

func main() {
	router := gin.Default()
	db := database.Connection()

	// Run catalog migrations first
	if err := database.RunMigrations(db); err != nil {
		log.Fatal("Failed to run catalog migrations:", err)
	}

	// Run user migrations
	err := user.RunMigration(db)
	if err != nil {
		log.Fatal("Failed to add or update db")
	}

	// Seed database
	if err := seeds.SeedOrSkip(db); err != nil {
		log.Fatal("Failed to run seeds", err)
	}

	////////////////Catalog Module////////////////////////////////
	catalogService := catalog.NewService(db)
	catalogController := catalog.NewController(catalogService)
	catalog.RegisterRouter(router, catalogController)

	//   ////////////////Product Module////////////////////////////////
	// 	productservice := product.NewService(db)
	// 	productcontroller := product.NewController(productservice)
	// 	product.RoutersRegister(router, productcontroller)
	// /////////////////User Module////////////////////////////////////
	// 	userservice := user.NewService(db)
	// 	usercontroller := user.NewController(userservice)
	// 	user.RoutersRegister(router, usercontroller)
	router.GET("/ping", func(c *gin.Context) {
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})

	router.Run()
}
