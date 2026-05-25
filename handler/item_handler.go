package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"supermarket/handler/request"
	"supermarket/service"
)

const (
	CreateItemPath = "POST /items"
	UpdateItemPath = "PUT /items"
	DeleteItemPath = "POST /items/delete"
	GetItemsPath   = "GET /items/{id}"
)

type ItemHandler struct {
	service service.ServiceDriver
}

func NewItemHandler(serveMux *http.ServeMux, m *Middleware, itemService service.ServiceDriver) {

	var itemHandler = &ItemHandler{
		service: itemService,
	}

	serveMux.HandleFunc(CreateItemPath, m.AuthenticationMiddleware(itemHandler.CreateItem))
	serveMux.HandleFunc(UpdateItemPath, m.AuthenticationMiddleware(itemHandler.UpdateItem))
	serveMux.HandleFunc(DeleteItemPath, m.AuthenticationMiddleware(itemHandler.DeleteItem))
	serveMux.HandleFunc(GetItemsPath, m.AuthenticationMiddleware(itemHandler.GetItemsByOrderID))

}

// CreateItem decodes the request to creare a new item.
// The appropriate error responses are sent in case of failure.
func (h *ItemHandler) CreateItem(w http.ResponseWriter, r *http.Request) {

	contextUserID := r.Context().Value("userID")
	userID, ok := contextUserID.(int32)
	if !ok {
		http.Error(w, "Failed to retrieve user id", http.StatusInternalServerError)
		return
	}

	var createItemRequest = &request.CreateItemRequest{}
	err := json.NewDecoder(r.Body).Decode(createItemRequest)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	err = h.service.CreateItem(userID, createItemRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// UpdateItem decodes the request to update an item.
// The appropriate error responses are sent in case of failure.
func (h *ItemHandler) UpdateItem(w http.ResponseWriter, r *http.Request) {

	contextUserID := r.Context().Value("userID")
	userID, ok := contextUserID.(int32)
	if !ok {
		http.Error(w, "Failed to retrieve user id", http.StatusInternalServerError)
		return
	}

	var updateItemRequest = &request.UpdateItemRequest{}
	err := json.NewDecoder(r.Body).Decode(updateItemRequest)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	err = h.service.UpdateItem(userID, updateItemRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// DeleteItem decodes the request to delete an item.
// The appropriate error responses are sent in case of failure.
func (h *ItemHandler) DeleteItem(w http.ResponseWriter, r *http.Request) {

	contextUserID := r.Context().Value("userID")
	userID, ok := contextUserID.(int32)
	if !ok {
		http.Error(w, "Failed to retrieve user id", http.StatusInternalServerError)
		return
	}

	var deleteItemRequest = &request.DeleteItemRequest{}
	err := json.NewDecoder(r.Body).Decode(deleteItemRequest)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteItem(userID, deleteItemRequest.OrderID, deleteItemRequest.ProductID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// GetItemsByOrderID retrieves all items of an order.
// The appropriate error responses are sent in case of failure.
func (h *ItemHandler) GetItemsByOrderID(w http.ResponseWriter, r *http.Request) {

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

	items, err := h.service.GetItemsByOrderID(int32(orderID), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(items)
	if err != nil {
		http.Error(w, "Failed to encode items", http.StatusInternalServerError)
		return
	}

}
