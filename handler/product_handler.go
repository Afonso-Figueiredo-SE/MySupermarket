package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"supermarket/handler/request"
	"supermarket/service"
)

const (
	CreateProductPath = "POST /products"
	UpdateProductPath = "PUT /products/{id}"
	DeleteProductPath = "DELETE /products/{id}"
	GetProductsPath   = "GET /products"
)

type ProductHandler struct {
	service service.ServiceDriver
}

func NewProductHandler(serveMux *http.ServeMux, m *Middleware, productService service.ServiceDriver) {

	var productHandler = &ProductHandler{
		service: productService,
	}

	serveMux.HandleFunc(CreateProductPath, m.AuthenticationMiddleware(m.RoleAuthorizationMiddleware(productHandler.CreateProduct)))
	serveMux.HandleFunc(UpdateProductPath, m.AuthenticationMiddleware(m.RoleAuthorizationMiddleware(productHandler.UpdateProduct)))
	serveMux.HandleFunc(DeleteProductPath, m.AuthenticationMiddleware(m.RoleAuthorizationMiddleware(productHandler.DeleteProduct)))
	serveMux.HandleFunc(GetProductsPath, productHandler.GetProducts)

}

// CreateProduct decodes the request to create a new product.
// The appropriate error responses are sent in case of failure.
func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {

	var req = &request.CreateProductRequest{}
	err := json.NewDecoder(r.Body).Decode(req)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	err = h.service.CreateProduct(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// UpdateProduct decodes the request to update a product.
// The appropriate error responses are sent in case of failure.
func (h *ProductHandler) UpdateProduct(w http.ResponseWriter, r *http.Request) {

	productID, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, "Invalid path parameter", http.StatusBadRequest)
		return
	}

	var updateProductRequest = &request.UpdateProductRequest{}
	err = json.NewDecoder(r.Body).Decode(updateProductRequest)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	err = h.service.UpdateProduct(int32(productID), updateProductRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// DeleteProduct deletes a product.
// The appropriate error responses are sent in case of failure.
func (h *ProductHandler) DeleteProduct(w http.ResponseWriter, r *http.Request) {

	productID, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		http.Error(w, "Invalid path parameter", http.StatusBadRequest)
		return
	}

	err = h.service.DeleteProduct(int32(productID))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

// GetProducts retrieves all products.
// The appropriate error responses are sent in case of failure.
func (h *ProductHandler) GetProducts(w http.ResponseWriter, r *http.Request) {

	products, err := h.service.GetProducts()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(products)
	if err != nil {
		http.Error(w, "Failed to encode products", http.StatusInternalServerError)
		return
	}

}
