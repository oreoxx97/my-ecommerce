package main

import (
	"github.com/gin-gonic/gin"
	"my-ecommerce/internal/middleware"
	"my-ecommerce/internal/wire"
)

func main() {
	r := gin.Default()

	// สร้าง handler ผ่าน wire
	authHandler := wire.InitializeAuthHandler()

	authUserMiddleware := middleware.AuthUsernameMiddleware(authHandler.Service())

	// auth routes
	r.POST("/login", authHandler.Login)
	r.POST("/refresh", authHandler.Refresh)
	r.POST("/logout", authHandler.Logout)

	// protected
	r.GET("/protected", authHandler.AuthMiddleware(), func(c *gin.Context) {
		username := c.GetString("username")
		c.JSON(200, gin.H{"message": "Hello " + username})
	})

	// Product routes
	productHandler := wire.InitializeProductHandler()

	r.GET("/products", productHandler.GetProducts)
	r.GET("/products/:id", productHandler.GetProductByID)
	r.POST("/products", productHandler.CreateProduct)
	r.PUT("/products/:id", productHandler.UpdateProduct)
	r.DELETE("/products/:id", productHandler.DeleteProduct)

	// user
	userHandler := wire.InitializeUserHandler()
	r.GET("/users", userHandler.GetAll)
	r.POST("/users", userHandler.Create)

	// company routes (protected)
	companyHandler := wire.InitializeCompanyHandler()
	r.GET("/companies", authUserMiddleware, companyHandler.GetAll)
	r.GET("/companies/:id", authUserMiddleware, companyHandler.GetByID)
	r.POST("/companies", authUserMiddleware, companyHandler.Create)

	r.Run(":8080") // http://localhost:8080

	
}
