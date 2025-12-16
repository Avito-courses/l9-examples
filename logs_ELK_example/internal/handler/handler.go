package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/l9/pizzeria/internal/logger"
	"github.com/l9/pizzeria/internal/model"
	"github.com/l9/pizzeria/internal/storage"
)

type Handler struct {
	storage storage.Storage
	logger  logger.Logger
}

func NewHandler(storage storage.Storage, logger logger.Logger) *Handler {
	return &Handler{
		storage: storage,
		logger:  logger,
	}
}

func (h *Handler) CreatePizza(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("create pizza request received")

	name := r.URL.Query().Get("name")
	if name == "" {
		h.logger.Warn("pizza name is empty")
		http.Error(w, "pizza name is required as query parameter", http.StatusBadRequest)
		return
	}

	priceStr := r.URL.Query().Get("price")
	var price float64 = 0.0
	if priceStr != "" {
		var err error
		price, err = strconv.ParseFloat(priceStr, 64)
		if err != nil {
			h.logger.Error("invalid price format", logger.NewField("price", priceStr), logger.NewField("error", err))
			http.Error(w, "invalid price format", http.StatusBadRequest)
			return
		}
	}

	pizza := &model.Pizza{
		Name:  name,
		Price: price,
	}

	createdPizza := h.storage.Create(pizza)
	h.logger.Info("pizza created successfully",
		logger.NewField("id", createdPizza.ID),
		logger.NewField("name", createdPizza.Name),
		logger.NewField("price", createdPizza.Price))

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdPizza)
}

func (h *Handler) GetPizza(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("get pizza request received", logger.NewField("method", r.Method))

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		h.logger.Warn("pizza id is missing in query")
		http.Error(w, "pizza id is required as query parameter", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		h.logger.Error("invalid pizza id", logger.NewField("id", idStr), logger.NewField("error", err))
		http.Error(w, "invalid pizza id", http.StatusBadRequest)
		return
	}

	pizza, exists := h.storage.Get(id)
	if !exists {
		h.logger.Warn("pizza not found", logger.NewField("id", id))
		http.Error(w, "pizza not found", http.StatusNotFound)
		return
	}

	h.logger.Info("pizza retrieved successfully",
		logger.NewField("id", pizza.ID),
		logger.NewField("name", pizza.Name),
		logger.NewField("price", pizza.Price))

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pizza)
}
