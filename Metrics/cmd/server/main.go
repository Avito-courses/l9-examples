package main

import (
	"net/http"
	"os"

	"github.com/l9/pizzeria/internal/handler"
	"github.com/l9/pizzeria/internal/metrics"
	"github.com/l9/pizzeria/internal/storage"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	pizzaStorage := storage.NewMemoryStorage()

	pizzaHandler := handler.NewHandler(pizzaStorage)

	metrics.StartSystemMetricsCollector()

	mux := http.NewServeMux()
	mux.HandleFunc("/pizza/create", pizzaHandler.CreatePizza)
	mux.HandleFunc("/pizza/get", pizzaHandler.GetPizza)

	mux.Handle("/metrics", promhttp.Handler())

	handlerWithMetrics := metrics.Middleware(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	if err := http.ListenAndServe(":"+port, handlerWithMetrics); err != nil {
		panic(err)
	}
}
