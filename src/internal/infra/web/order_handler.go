package web

import (
	"encoding/json"
	"net/http"

	"github.com/devfullcycle/20-clean-arch/internal/entity"
	"github.com/devfullcycle/20-clean-arch/internal/usecase"
	"github.com/devfullcycle/20-clean-arch/pkg/events"
)

// WebOrderHandler manages HTTP requests for creating orders.
type WebOrderHandler struct {
	EventDispatcher events.EventDispatcher
	OrderRepository entity.OrderRepository
	OrderCreated    events.Event
}

// NewWebOrderHandler initializes a new WebOrderHandler instance.
func NewWebOrderHandler(
	eventDispatcher events.EventDispatcher,
	orderRepository entity.OrderRepository,
	orderCreated events.Event,
) *WebOrderHandler {
	return &WebOrderHandler{
		EventDispatcher: eventDispatcher,
		OrderRepository: orderRepository,
		OrderCreated:    orderCreated,
	}
}

// Create processes the POST request, executes the UseCase, and returns a JSON response.
func (h *WebOrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var dto usecase.OrderInputDTO
	err := json.NewDecoder(r.Body).Decode(&dto)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	createOrder := usecase.NewCreateOrderUseCase(h.OrderRepository, h.OrderCreated, h.EventDispatcher)

	output, err := createOrder.Execute(dto)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	err = json.NewEncoder(w).Encode(output)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// List processes the GET request, executes the list orders UseCase, and returns a JSON response.
func (h *WebOrderHandler) List(w http.ResponseWriter, r *http.Request) {
	listOrders := usecase.NewListOrdersUseCase(h.OrderRepository)
	output, err := listOrders.Execute()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	err = json.NewEncoder(w).Encode(output)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

