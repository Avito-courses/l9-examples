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

const serviceName = "service2"

func main() {
	collectorURL := getEnv("OTEL_COLLECTOR_URL", "otel-collector:4317")
	tp, err := tracing.InitTracer(serviceName, collectorURL)
	mustNoError(err, "failed to initialize tracer")
	defer func() { mustNoError(tp.Shutdown(context.Background()), "failed to shutdown tracer") }()

	client := tracing.NewTracedClient()
	service3URL := getEnv("SERVICE3_URL", "http://service3:8085")

	http.Handle("/prepare", otelhttp.NewHandler(
		http.HandlerFunc(handlePrepare(client, service3URL)),
		"service2.prepare",
	))

	http.Handle("/ingredients", otelhttp.NewHandler(
		http.HandlerFunc(handleIngredients(client, service3URL)),
		"service2.ingredients",
	))

	port := getEnv("PORT", "8081")
	fmt.Printf("%s listening on :%s\n", serviceName, port)
	mustNoError(http.ListenAndServe(":"+port, nil), "server failed")
}

func handlePrepare(client *http.Client, service3URL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracing.StartSpan(r.Context(), serviceName, "prepare_order")
		defer span.End()

		ctx, processingSpan := tracing.StartSpan(ctx, serviceName, "long_processing")
		time.Sleep(2 * time.Second)
		processingSpan.End()

		ctx, callSpan := tracing.StartSpan(ctx, serviceName, "call_service3")
		_, err := tracing.CallService(ctx, client, "POST", service3URL+"/cook")
		callSpan.End()

		if err != nil {
			span.RecordError(err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		respondJSON(w, map[string]string{
			"status":  "prepared",
			"message": "Order prepared successfully",
		})
	}
}

func handleIngredients(client *http.Client, service3URL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracing.StartSpan(r.Context(), serviceName, "check_ingredients")
		defer span.End()

		ctx, checkSpan := tracing.StartSpan(ctx, serviceName, "warehouse_check")
		time.Sleep(2 * time.Second)
		checkSpan.End()

		ctx, callSpan := tracing.StartSpan(ctx, serviceName, "call_service3_courier")
		_, err := tracing.CallService(ctx, client, "GET", service3URL+"/courier")
		callSpan.End()

		if err != nil {
			span.RecordError(err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		respondJSON(w, map[string]interface{}{
			"status":      "success",
			"ingredients": []string{"dough", "tomato sauce", "mozzarella", "basil"},
			"stock":       "available",
		})
	}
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
