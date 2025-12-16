package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/l9/pizzeria-tracing/internal/model"
	"github.com/l9/pizzeria-tracing/internal/tracing"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

const serviceName = "service1"

func main() {
	collectorURL := getEnv("OTEL_COLLECTOR_URL", "otel-collector:4317")
	tp, err := tracing.InitTracer(serviceName, collectorURL)
	mustNoError(err, "failed to initialize tracer")
	defer func() { mustNoError(tp.Shutdown(context.Background()), "failed to shutdown tracer") }()

	client := tracing.NewTracedClient()
	service2URL := getEnv("SERVICE2_URL", "http://service2:8084")

	http.Handle("/order", otelhttp.NewHandler(
		http.HandlerFunc(handleOrder(client, service2URL)),
		"service1.order",
	))

	http.Handle("/delivery", otelhttp.NewHandler(
		http.HandlerFunc(handleDelivery(client, service2URL)),
		"service1.delivery",
	))

	port := getEnv("PORT", "8080")
	fmt.Printf("%s listening on :%s\n", serviceName, port)
	mustNoError(http.ListenAndServe(":"+port, nil), "server failed")
}

func handleOrder(client *http.Client, service2URL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracing.StartSpan(r.Context(), serviceName, "create_order")
		defer span.End()

		order := &model.Order{ID: 1, Pizza: "Margherita", Status: "processing"}

		ctx, callSpan := tracing.StartSpan(ctx, serviceName, "call_service2")
		_, err := tracing.CallService(ctx, client, "POST", service2URL+"/prepare")
		callSpan.End()

		if err != nil {
			span.RecordError(err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		order.Status = "completed"
		respondJSON(w, order)
	}
}

func handleDelivery(client *http.Client, service2URL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := tracing.StartSpan(r.Context(), serviceName, "check_delivery")
		defer span.End()

		ctx, validateSpan := tracing.StartSpan(ctx, serviceName, "validate_address")
		time.Sleep(1 * time.Second)
		validateSpan.End()

		ctx, callSpan := tracing.StartSpan(ctx, serviceName, "call_service2_ingredients")
		_, err := tracing.CallService(ctx, client, "GET", service2URL+"/ingredients")
		callSpan.End()

		if err != nil {
			span.RecordError(err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		respondJSON(w, map[string]string{
			"status":        "success",
			"delivery":      "available",
			"address":       "123 Pizza Street",
			"delivery_time": "30 minutes",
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
