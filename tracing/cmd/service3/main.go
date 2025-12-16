package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/l9/pizzeria-tracing/internal/tracing"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

const serviceName = "service3"

func main() {
	collectorURL := getEnv("OTEL_COLLECTOR_URL", "otel-collector:4317")
	tp, err := tracing.InitTracer(serviceName, collectorURL)
	mustNoError(err, "failed to initialize tracer")
	defer func() { mustNoError(tp.Shutdown(context.Background()), "failed to shutdown tracer") }()

	http.Handle("/cook", otelhttp.NewHandler(
		http.HandlerFunc(handleCook),
		"service3.cook",
	))

	http.Handle("/courier", otelhttp.NewHandler(
		http.HandlerFunc(handleCourier),
		"service3.courier",
	))

	port := getEnv("PORT", "8082")
	fmt.Printf("%s listening on :%s\n", serviceName, port)
	mustNoError(http.ListenAndServe(":"+port, nil), "server failed")
}

func handleCook(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracing.StartSpan(r.Context(), serviceName, "cook_pizza")
	defer span.End()

	ctx, thinkSpan := tracing.StartSpan(ctx, serviceName, "long_thinking")
	time.Sleep(3 * time.Second)
	thinkSpan.End()

	ctx, errorSpan := tracing.StartSpan(ctx, serviceName, "error_occurred")
	err := fmt.Errorf("oven is broken")
	errorSpan.RecordError(err)
	errorSpan.End()
	span.RecordError(err)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]string{
		"error":   "oven_broken",
		"message": "Oven is broken, cannot cook pizza",
	})
}

func handleCourier(w http.ResponseWriter, r *http.Request) {
	ctx, span := tracing.StartSpan(r.Context(), serviceName, "check_courier")
	defer span.End()

	ctx, searchSpan := tracing.StartSpan(ctx, serviceName, "search_available_courier")
	time.Sleep(1 * time.Second)
	searchSpan.End()

	respondJSON(w, map[string]interface{}{
		"status":         "success",
		"courier":        "available",
		"courier_name":   "Mario",
		"estimated_time": "20 minutes",
	})
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func mustNoError(err error, msg string) {
	if err != nil {
		panic(fmt.Sprintf("%s: %v", msg, err))
	}
}

func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
