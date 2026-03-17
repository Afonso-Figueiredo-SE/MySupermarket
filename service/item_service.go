package service

import (
	"errors"
	"supermarket/handler/request"
	"supermarket/repository"
)

// CreateItem updates the total price of an order and creates a new item for a given order id.
func (s *Service) CreateItem(userID int32, req *request.CreateItemRequest) error {

	order, err := s.databaseDriver.GetOrderByOrderIdAndUserID(req.OrderID, userID)
	if err != nil {
		return errors.New("Could not find order")
	}

	product, err := s.databaseDriver.GetProductByID(req.ProductID)
	if err != nil {
		return errors.New("Could not find product")
	}

	var newPrice = product.Price*float64(req.Quantity) + order.TotalPrice

	err = s.databaseDriver.UpdateOrderTotalPrice(req.OrderID, newPrice)
	if err != nil {
		return errors.New("Could not update order")
	}

	var item = &repository.Item{
		OrderID:   req.OrderID,
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
		Price:     product.Price,
	}

	err = s.databaseDriver.CreateItem(item)
	if err != nil {
		return errors.New("Could not create item")
	}

	return nil
}

// UpdateItem updates an item of a given user id
func (s *Service) UpdateItem(userID int32, req *request.UpdateItemRequest) error {

	// Get the product, order and old item to update the total price of the order
	order, err := s.databaseDriver.GetOrderByOrderIdAndUserID(req.OrderID, userID)
	if err != nil {
		return errors.New("Could not find order")
	}

	product, err := s.databaseDriver.GetProductByID(req.ProductID)
	if err != nil {
		return errors.New("Could not find product")
	}

	oldItem, err := s.databaseDriver.GetItemsByOrderIDAndProductID(req.OrderID, req.ProductID)
	if err != nil {
		return errors.New("Could not find item")
	}

	var newPrice = order.TotalPrice - float64(oldItem.Quantity)*product.Price + float64(req.Quantity)*product.Price

	err = s.databaseDriver.UpdateOrderTotalPrice(req.OrderID, newPrice)
	if err != nil {
		return errors.New("Could not update order")
	}

	var item = &repository.Item{
		Quantity: req.Quantity,
		Price:    product.Price,
	}

	err = s.databaseDriver.UpdateItem(req.OrderID, req.ProductID, item)
	if err != nil {
		return errors.New("Could not update item")
	}

	return nil
}

// DeleteItem removes an item by order id and product id.
func (s *Service) DeleteItem(userID, orderID, productID int32) error {

	// Get the product, order and old item to update the total price of the order
	order, err := s.databaseDriver.GetOrderByOrderIdAndUserID(orderID, userID)
	if err != nil {
		return errors.New("Could not find order")
	}

	product, err := s.databaseDriver.GetProductByID(productID)
	if err != nil {
		return errors.New("Could not find product")
	}

	oldItem, err := s.databaseDriver.GetItemsByOrderIDAndProductID(orderID, productID)
	if err != nil {
		return errors.New("Could not find item")
	}

	var newPrice = order.TotalPrice - product.Price*float64(oldItem.Quantity)

	err = s.databaseDriver.UpdateOrderTotalPrice(orderID, newPrice)
	if err != nil {
		return errors.New("Could not update order")
	}

	err = s.databaseDriver.DeleteItem(orderID, productID)
	if err != nil {
		return errors.New("Could not delete item")
	}

	return nil
}

// GetItemsByOrderID retrieves all items of a given order.
func (s *Service) GetItemsByOrderID(orderID int32, userID int32) ([]*request.GetItemResponse, error) {

	// Verify if the order belongs to the user
	err := s.verifyIfOrderBelongsToUser(orderID, userID)
	if err != nil {
		return nil, errors.New("Could not find order")
	}

	items, err := s.databaseDriver.GetItemsByOrderID(orderID)
	if err != nil {
		return nil, errors.New("Could not find items")
	}

	var response = []*request.GetItemResponse{}
	for _, item := range items {
		var newItem = &request.GetItemResponse{
			OrderID:   orderID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     item.Price,
		}
		response = append(response, newItem)
	}

	return response, nil
}
