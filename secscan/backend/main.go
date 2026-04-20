package main

import (
	"os"

	"secscan/backend/internal/api"
	"secscan/backend/internal/scanner"
	logutil "secscan/backend/internal/utils/logger"
)

func main() {
	logger := logutil.New()
	service := scanner.NewService(logger)

	router := api.NewRouter(service, logger)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger.Info("starting secscan backend", "port", port)
	if err := router.Run(":" + port); err != nil {
		logger.Error("backend terminated", "error", err)
		os.Exit(1)
	}
}
