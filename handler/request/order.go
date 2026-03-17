package request

// UpdateOrderRequest represents the request payload for updating an order.
type UpdateOrderRequest struct {
	State string `json:"state"`
}

// GetOrderResponse represents the request payload for retrieving an order.
type GetOrderResponse struct {
	ID           int32   `json:"id"`
	UserID       int32   `json:"userID"`
	TotalPrice   float64 `json:"totalPrice"`
	CreationDate string  `json:"creationDate"`
	State        string  `json:"state"`
}
