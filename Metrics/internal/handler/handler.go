package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/l9/pizzeria/internal/model"
	"github.com/l9/pizzeria/internal/storage"
)

type Handler struct {
	storage storage.Storage
}

func NewHandler(storage storage.Storage) *Handler {
	return &Handler{
		storage: storage,
	}
}

func (h *Handler) CreatePizza(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		http.Error(w, "pizza name is required as query parameter", http.StatusBadRequest)
		return
	}

	priceStr := r.URL.Query().Get("price")
	var price float64 = 0.0
	if priceStr != "" {
		var err error
		price, err = strconv.ParseFloat(priceStr, 64)
		if err != nil {
			http.Error(w, "invalid price format", http.StatusBadRequest)
			return
		}
	}

	pizza := &model.Pizza{
		Name:  name,
		Price: price,
	}

	createdPizza := h.storage.Create(pizza)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(createdPizza)
}

func (h *Handler) GetPizza(w http.ResponseWriter, r *http.Request) {
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		http.Error(w, "pizza id is required as query parameter", http.StatusBadRequest)
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid pizza id", http.StatusBadRequest)
		return
	}

	pizza, exists := h.storage.Get(id)
	if !exists {
		http.Error(w, "pizza not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pizza)
}
