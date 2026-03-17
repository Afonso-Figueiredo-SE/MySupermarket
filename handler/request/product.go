package request

// CreateProductRequest reepresents the payload for creating a new product.
type CreateProductRequest struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// UpdateProductRequest represents the payload for updating an existing product.
type UpdateProductRequest struct {
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}

// GetProductResponse represents the request payload for retrieving all products.
type GetProductResponse struct {
	ID            int32   `json:"id"`
	Name          string  `json:"name"`
	Price         float64 `json:"price"`
	StockQuantity int32   `json:"stockQuantity"`
}
