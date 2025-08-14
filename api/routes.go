package api

import (
	"github.com/gin-gonic/gin"
	"github.com/zquintana/weather-go/model"
	"github.com/zquintana/weather-go/services"
	"log"
)

func SetupRoutes(g *gin.Engine) {
	g.GET("/weather/:coordinates", func(c *gin.Context) {
		coords, err := services.NewCoordinatesFromString(c.Param("coordinates"))
		if err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		w := services.NewWeather()
		resp, err := w.GetForecast(coords)
		if err != nil {
			log.Printf("Error getting weather: %v\n", err)
			c.JSON(500, gin.H{"error": "unknown error occurred"})
			return
		}

		c.JSON(200, model.NewApiWeatherResponse(resp))
	})
}
