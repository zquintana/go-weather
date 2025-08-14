package main

import (
	"github.com/gin-gonic/gin"
	"github.com/zquintana/weather-go/api"
	"log"
)

func main() {
	router := gin.Default()
	api.SetupRoutes(router)

	port := ":8080"
	log.Printf("Starting server on port %s...", port)
	if err := router.Run(port); err != nil {
		log.Fatalf("Failed to start server: %v\n", err)
	}
}
