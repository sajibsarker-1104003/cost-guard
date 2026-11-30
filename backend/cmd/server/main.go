package main

import (
	"log"
	"os"

	"github.com/cost-guard/backend/internal/config"
	"github.com/cost-guard/backend/internal/handlers"
	"github.com/cost-guard/backend/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/rs/cors"

	_ "github.com/cost-guard/backend/docs" // swagger docs
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Cost Guard API
// @version         1.0
// @description     AWS Cost Anomaly Detection + Waste Finder API for early-stage SaaS teams
// @termsOfService  http://swagger.io/terms/

// @contact.name   Cost Guard Support
// @contact.email  support@costguard.dev

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @schemes   http https
func main() {
	// Load .env if present
	_ = godotenv.Load()

	cfg := config.Load()

	// Initialize services
	costService, err := services.NewCostService(cfg)
	if err != nil {
		log.Printf("Warning: Cost service init failed (will use mock data): %v", err)
	}

	alertService := services.NewAlertService(cfg)

	// Setup router
	r := gin.Default()

	// CORS
	c := cors.New(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000", "http://127.0.0.1:3000", "*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
	})
	r.Use(func(ctx *gin.Context) {
		c.HandlerFunc(ctx.Writer, ctx.Request)
		if ctx.Request.Method == "OPTIONS" {
			ctx.AbortWithStatus(204)
			return
		}
		ctx.Next()
	})

	// Health
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "cost-guard"})
	})

	// Swagger UI
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes
	api := r.Group("/api/v1")
	{
		h := handlers.NewHandler(costService, alertService)

		api.GET("/dashboard", h.GetDashboard)
		api.GET("/costs/summary", h.GetCostSummary)
		api.GET("/costs/breakdown", h.GetCostBreakdown)
		api.GET("/anomalies", h.GetAnomalies)
		api.GET("/waste", h.GetWasteResources)
		api.POST("/alerts/test", h.TestAlert)
		api.GET("/recommendations", h.GetRecommendations)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Cost Guard backend starting on :%s", port)
	log.Printf("Swagger UI → http://localhost:%s/swagger/index.html", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal(err)
	}
}
