package main

import (
	"go-api/controller"
	"go-api/db"
	"go-api/repository"
	"go-api/usecase"

	"github.com/gin-gonic/gin"
)

func main() {

	server := gin.Default()

	dbConnection, err := db.ConnectDb()
	if(err != nil) {
		panic(err)
	}

	//camada de repository
	ProductRepository := repository.NewProductRepository(dbConnection)
	//camada usecase
	ProductUseCase := usecase.NewProductUseCase(ProductRepository)
	//camada de constrollers
	ProductController := controller.NewProductController(ProductUseCase)
	
	server.GET("/ping", func(ctx *gin.Context){
		ctx.JSON(200, gin.H{
			"message": "pong",
		})
	})
	
	server.POST("/product", ProductController.CreateProduct)

	server.GET("/products", ProductController.GetProducts)

	server.GET("/product/:productId", ProductController.GetProductById)

	server.Run(":8080")
}