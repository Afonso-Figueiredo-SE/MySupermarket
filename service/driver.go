package service

import (
	"supermarket/handler/request"
)

type ServiceDriver interface {

	// Item use cases
	CreateItem(userID int32, req *request.CreateItemRequest) error
	UpdateItem(userID int32, req *request.UpdateItemRequest) error
	DeleteItem(userID int32, orderID, productID int32) error
	GetItemsByOrderID(orderID int32, userID int32) ([]*request.GetItemResponse, error)

	// Order use cases
	CreateOrder(userID int32) error
	UpdateOrder(userID, orderID int32, req *request.UpdateOrderRequest) error
	DeleteOrder(orderID, userID int32) error
	GetOrdersByUserID(userID int32) ([]*request.GetOrderResponse, error)
	GetCartOrderByUserID(userID int32) (*request.GetOrderResponse, error)

	// Product use cases
	CreateProduct(req *request.CreateProductRequest) error
	UpdateProduct(productID int32, req *request.UpdateProductRequest) error
	DeleteProduct(productID int32) error
	GetProducts() ([]*request.GetProductResponse, error)

	// User use cases
	CreateUser(req *request.CreateUserRequest) error
	UpdateUserPassword(userID int32, newPassword string) error
	DeleteUser(userID int32) error
	Login(req *request.LoginRequest) (*request.LoginResponse, error)
}
