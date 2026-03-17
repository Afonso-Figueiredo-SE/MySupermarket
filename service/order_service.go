package service

import (
	"errors"
	"supermarket/handler/request"
	"supermarket/repository"
)

// CreateOrder creates a new order for a given user ID if there is no cart order
func (s *Service) CreateOrder(userID int32) error {

	exists, err := s.databaseDriver.VerifyIfCartOrderExits(userID)
	if err != nil {
		return errors.New("Could not verify if cart order exists")
	}

	if exists {
		return errors.New("Cart order already exists")
	}

	var order = &repository.Order{
		UserID: userID,
	}

	err = s.databaseDriver.CreateOrder(order)
	if err != nil {
		return errors.New("Could not create order")
	}

	return nil
}

func (s *Service) verifyState(state string) (repository.StateType, error) {

	switch state {
	case string(repository.StateCart):
		return repository.StateCart, nil
	case string(repository.StatePaid):
		return repository.StatePaid, nil
	default:
		return "", errors.New("invalid state value")
	}
}

// UpdateOrder verifies the product state and updates an existing product
func (s *Service) UpdateOrder(userID, orderID int32, req *request.UpdateOrderRequest) error {

	state, err := s.verifyState(req.State)
	if err != nil {
		return err
	}

	err = s.databaseDriver.UpdateOrderStateByIDAndUserID(orderID, userID, state)
	if err != nil {
		return errors.New("Could not update order")
	}
	return nil
}

// DeleteOrder removes an order by ID.
func (s *Service) DeleteOrder(orderID, userID int32) error {

	err := s.databaseDriver.DeleteOrderByIDAndUserID(orderID, userID)
	if err != nil {
		return errors.New("Could not delete order")
	}
	return nil
}

// GetOrdersByUserID retrieves all order of a given user id.
func (s *Service) GetOrdersByUserID(userID int32) ([]*request.GetOrderResponse, error) {
	orders, err := s.databaseDriver.GetOrdersByUserID(userID)
	if err != nil {
		return nil, errors.New("Could not find orders")
	}

	var response = []*request.GetOrderResponse{}
	for _, order := range orders {
		var newOrder = &request.GetOrderResponse{
			ID:           order.ID,
			UserID:       userID,
			TotalPrice:   order.TotalPrice,
			CreationDate: order.CreationDate,
			State:        string(order.State),
		}
		response = append(response, newOrder)
	}

	return response, nil
}

// verifyIfOrderBelongsToUser returns an error if the given order id does not belong to the given user id
func (s *Service) verifyIfOrderBelongsToUser(orderID, userID int32) error {

	// Verify if the order belongs to the user
	exists, err := s.databaseDriver.VerifyIfOrderBelongsToUser(orderID, userID)
	if err != nil {
		return err
	}

	if !exists {
		return errors.New("Invalid order")
	}

	return nil
}

// GetCartOrderByUserID retrieves the cart order of a given user id.
func (s *Service) GetCartOrderByUserID(userID int32) (*request.GetOrderResponse, error) {

	order, err := s.databaseDriver.GetOrderByUserIDAndState(userID, repository.StateCart)
	if err != nil {
		return nil, errors.New("Could not find cart order")
	}

	var resp = &request.GetOrderResponse{
		ID:           order.ID,
		UserID:       userID,
		TotalPrice:   order.TotalPrice,
		CreationDate: order.CreationDate,
		State:        string(repository.StateCart),
	}

	return resp, nil

}
