package main

import (
	"fmt"
	"net/http"

	"github.com/joho/godotenv"
	_ "github.com/jyotishmoy12/asset-engine/docs"
	"github.com/jyotishmoy12/asset-engine/internal/database"
	"github.com/jyotishmoy12/asset-engine/internal/service"
	"github.com/jyotishmoy12/asset-engine/internal/storage"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/swaggo/http-swagger"
)

// @title Asset Intelligence Engine API
// @version 1.0
// @description This is a high-performance asset management server.
// @host localhost:8080
// @BasePath /
func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("No .env file found, using system environment variables")
	}
	r2, err := storage.NewR2Client()
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to R2: %v", err))
	}
	es, err := database.NewESClient()
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to ES: %v", err))
	}
	redis, err := database.NewRedisClient()
	if err != nil {
		panic(fmt.Sprintf("Failed to connect to Redis: %v", err))
	}
	svc := service.NewAssetService(r2, es, redis)
	http.HandleFunc("/upload", svc.UploadHandler)
	http.Handle("/metrics", promhttp.Handler())

	http.Handle("/swagger/", httpSwagger.WrapHandler)
	http.HandleFunc("/search", svc.SearchHandler)

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Asset Engine is fully operational with Redis, ES, and R2")
	})

	fmt.Println("Server starting on :8080...")
	fmt.Println("Swagger UI: http://localhost:8080/swagger/index.html")
	fmt.Println("Metrics: http://localhost:8080/metrics")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		panic(err)
	}
}
