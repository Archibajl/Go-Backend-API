package main

import (
	"fmt"
	"log"
	"net/http"

	"backend_api/internal/config"
	"backend_api/internal/handlers"
	"backend_api/internal/logger"
	"backend_api/internal/router"
)

func main() {
	// Initialize logger
	appLogger, err := logger.New("common.log")
	if err != nil {
		log.Fatalf("Failed to create logger: %v", err)
	}
	defer appLogger.Close()

	appLogger.Info("Starting Go Backend API with Azure integration...")

	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		appLogger.Error(fmt.Sprintf("Failed to load configuration: %v", err))
		log.Fatalf("Configuration error: %v", err)
	}

	appLogger.Info(fmt.Sprintf("Configuration loaded - Auth method: %s", cfg.AuthMethod))

	// Create Azure handlers
	azureHandlers, err := handlers.NewAzureHandlers(cfg, appLogger)
	if err != nil {
		appLogger.Error(fmt.Sprintf("Failed to create Azure handlers: %v", err))
		log.Fatalf("Azure initialization error: %v\nPlease ensure you have configured Azure credentials correctly.", err)
	}

	appLogger.Info("Azure handlers initialized successfully")

	// Create router
	r := router.NewRouter(appLogger)

	// Register Azure/OneDrive routes
	r.Handle("GET", "/azure/test", azureHandlers.TestConnection)
	r.Handle("GET", "/azure/photos", azureHandlers.ListPhotos)
	r.Handle("GET", "/azure/photo", azureHandlers.GetPhoto)
	r.Handle("GET", "/azure/photo/download", azureHandlers.DownloadPhoto)
	r.Handle("GET", "/azure/photo/thumbnail", azureHandlers.GetThumbnail)
	r.Handle("GET", "/azure/photos/search", azureHandlers.SearchPhotos)

	// Register basic routes
	r.Handle("GET", "/", helloHandler(appLogger))
	r.Handle("GET", "/health", healthHandler)

	// Create and start server
	server := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: r,
	}

	appLogger.Info(fmt.Sprintf("Server starting on port %s", cfg.ServerPort))
	appLogger.Info("Available endpoints:")
	appLogger.Info("  GET /azure/test - Test Azure connection")
	appLogger.Info("  GET /azure/photos?folder=<path> - List photos from OneDrive folder")
	appLogger.Info("  GET /azure/photo?id=<photo_id> - Get photo metadata")
	appLogger.Info("  GET /azure/photo/download?id=<photo_id> - Download photo")
	appLogger.Info("  GET /azure/photo/thumbnail?id=<photo_id>&size=<small|medium|large> - Get photo thumbnail")
	appLogger.Info("  GET /azure/photos/search?q=<query> - Search photos")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		appLogger.Error(fmt.Sprintf("Server error: %v", err))
		log.Fatalf("Server failed: %v", err)
	}
}

func helloHandler(logger *logger.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logger.Info("Hello endpoint called")
		fmt.Fprint(w, "Go Backend API with Azure Integration\n")
		fmt.Fprint(w, "Use /azure/test to test your Azure connection\n")
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"status":"healthy"}`)
}
