package request

// CreateItemRequest represents the request payload for creating an item.
type CreateItemRequest struct {
	OrderID   int32 `json:"orderID"`
	ProductID int32 `json:"productID"`
	Quantity  int32 `json:"quantity"`
}

// UpdateItemRequest represents the request payload for updating an item.
type UpdateItemRequest struct {
	OrderID   int32 `json:"orderID"`
	ProductID int32 `json:"productID"`
	Quantity  int32 `json:"quantity"`
}

// GetItemResponse represents the request payload for retrieving an item.
type GetItemResponse struct {
	OrderID   int32   `json:"orderID"`
	ProductID int32   `json:"productID"`
	Quantity  int32   `json:"quantity"`
	Price     float64 `json:"price"`
}

// DeleteItemRequest represents the request payload for deleting an item.
type DeleteItemRequest struct {
	OrderID   int32 `json:"orderID"`
	ProductID int32 `json:"productID"`
}
