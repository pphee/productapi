// @title           Product API
// @version         1.0
// @description     REST API for product management
// @host            localhost:8080
// @BasePath        /

package main

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/pphee/productapi/docs"
	"github.com/pphee/productapi/config"
	"github.com/pphee/productapi/handler"
	"github.com/pphee/productapi/repository"
	"github.com/pphee/productapi/store"
	"github.com/pphee/productapi/usecase"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := store.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("connect db: %v", err)
	}

	productRepo := repository.NewProductRepository(db)
	productUC := usecase.NewProductUsecase(productRepo)
	productHandler := handler.NewProductHandler(productUC)

	r := gin.Default()

	r.POST("/product", productHandler.CreateProduct)
	r.PATCH("/product/:id", productHandler.UpdateProduct)
	r.GET("/api-docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	addr := fmt.Sprintf(":%d", cfg.AppPort)
	log.Printf("server listening on %s", addr)
	log.Fatal(r.Run(addr))
}
