package main

import (
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/syeali-bp/go-practice/config/database"
	"github.com/syeali-bp/go-practice/config/database/Seeds"
	"github.com/syeali-bp/go-practice/internal/catalog"
	"github.com/syeali-bp/go-practice/internal/user"
	"github.com/syeali-bp/go-practice/middleware"
)

func main() {
	router := gin.Default()

	// Centralised error handling for every route registered below.
	router.Use(middleware.ErrorHandler())
	router.HandleMethodNotAllowed = true
	router.NoRoute(middleware.NotFoundHandler())
	router.NoMethod(middleware.MethodNotAllowedHandler())

	db, err := database.Connection()
	if err != nil {
		log.Fatal("Failed to connect to the database:", err)
	}

	// Run catalog migrations first
	if err := database.RunMigrations(db); err != nil {
		log.Fatal("Failed to run catalog migrations:", err)
	}

	// Run user migrations
	err = user.RunMigration(db)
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
