package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"supermarket/handler/request"
	"supermarket/service"
)

const (
	CreateOrderPath  = "POST /orders"
	UpdateOrderPath  = "PUT /orders/{id}"
	DeleteOrderPath  = "DELETE /orders/{id}"
	GetOrdersPath    = "GET /orders"
	GetCartOrderPath = "GET /orders/cart"
)

type OrderHandler struct {
	service service.ServiceDriver
}

func NewOrderHandler(serveMux *http.ServeMux, m *Middleware, orderService service.ServiceDriver) {

	var orderHandler = &OrderHandler{
		service: orderService,
	}

	serveMux.HandleFunc(CreateOrderPath, m.AuthenticationMiddleware(orderHandler.CreateOrder))
	serveMux.HandleFunc(UpdateOrderPath, m.AuthenticationMiddleware(orderHandler.UpdateOrder))
	serveMux.HandleFunc(DeleteOrderPath, m.AuthenticationMiddleware(orderHandler.DeleteOrder))
	serveMux.HandleFunc(GetOrdersPath, m.AuthenticationMiddleware(orderHandler.GetOrders))
	serveMux.HandleFunc(GetCartOrderPath, m.AuthenticationMiddleware(orderHandler.GetCartOrder))
}

// CreateOrder creates a new order.
// The appropriate error responses are sent in case of failure.
func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {

	contextUserID := r.Context().Value("userID")
	userID, ok := contextUserID.(int32)
	if !ok {
		http.Error(w, "Failed to retrieve user id", http.StatusInternalServerError)
		return
	}

	err := h.service.CreateOrder(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// UpdateOrder decodes the request to update a order.
// The appropriate error responses are sent in case of failure.
func (h *OrderHandler) UpdateOrder(w http.ResponseWriter, r *http.Request) {

	contextUserID := r.Context().Value("userID")
	userID, ok := contextUserID.(int32)
	if !ok {
		http.Error(w, "Failed to retrieve user id", http.StatusInternalServerError)
		return
	}

	orderID, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, "Invalid path parameter", http.StatusBadRequest)
		return
	}

	var updateOrderRequest = &request.UpdateOrderRequest{}
	err = json.NewDecoder(r.Body).Decode(updateOrderRequest)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	err = h.service.UpdateOrder(userID, int32(orderID), updateOrderRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// DeleteOrder deletes an order.
// The appropriate error responses are sent in case of failure.
func (h *OrderHandler) DeleteOrder(w http.ResponseWriter, r *http.Request) {

	contextUserID := r.Context().Value("userID")
	userID, ok := contextUserID.(int32)
	if !ok {
		http.Error(w, "Failed to retrieve user id", http.StatusInternalServerError)
		return
	}

	orderID, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, "Invalid path parameter", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteOrder(int32(orderID), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// GetOrders retrieves all orders of a user.
// The appropriate error responses are sent in case of failure.
func (h *OrderHandler) GetOrders(w http.ResponseWriter, r *http.Request) {

	contextUserID := r.Context().Value("userID")
	userID, ok := contextUserID.(int32)
	if !ok {
		http.Error(w, "Failed to retrieve user id", http.StatusInternalServerError)
		return
	}

	orders, err := h.service.GetOrdersByUserID(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(orders)
	if err != nil {
		http.Error(w, "Failed to encode orders", http.StatusInternalServerError)
		return
	}

}

// GetCartOrder retrieves the car order of a user.
// The appropriate error responses are sent in case of failure.
func (h *OrderHandler) GetCartOrder(w http.ResponseWriter, r *http.Request) {

	contextUserID := r.Context().Value("userID")
	userID, ok := contextUserID.(int32)
	if !ok {
		http.Error(w, "Failed to retrieve user id", http.StatusInternalServerError)
		return
	}

	order, err := h.service.GetCartOrderByUserID(userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(order)
	if err != nil {
		http.Error(w, "Failed to encode orders", http.StatusInternalServerError)
		return
	}

}
