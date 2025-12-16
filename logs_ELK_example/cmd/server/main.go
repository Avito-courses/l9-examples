package main

import (
	"log"
	"net/http"
	"os"

	"github.com/l9/pizzeria/internal/handler"
	"github.com/l9/pizzeria/internal/logger"
	"github.com/l9/pizzeria/internal/storage"
)

func main() {
	appLogger, err := logger.NewZapAdapter()
	if err != nil {
		log.Fatalf("failed to initialize logger: %v", err)
	}
	defer appLogger.Sync()

	appLogger.Info("starting pizzeria application")

	pizzaStorage := storage.NewMemoryStorage()

	pizzaHandler := handler.NewHandler(pizzaStorage, appLogger)

	http.HandleFunc("/pizza/create", pizzaHandler.CreatePizza)
	http.HandleFunc("/pizza/get", pizzaHandler.GetPizza)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	appLogger.Info("server starting", logger.NewField("port", port))
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		appLogger.Error("server failed", logger.NewField("error", err))
		log.Fatalf("server failed: %v", err)
	}
}
