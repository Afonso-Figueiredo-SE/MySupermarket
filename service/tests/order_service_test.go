package test

import (
	"supermarket/handler/request"
	"supermarket/internal/authenticator"
	"supermarket/internal/configuration"
	"supermarket/repository"
	"supermarket/service"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestCreateOrder tests the create order use case

func TestCreateOrder(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID int32

		CartOrderExits      bool
		CartOrderExitsError error
		CreateOrderError    error
		ExpectedError       error
	}{
		{
			UserID: 1,

			CartOrderExits:      false,
			CartOrderExitsError: nil,
			CreateOrderError:    nil,
			ExpectedError:       nil,
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("")
	var config = &configuration.Configuration{}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		var order = &repository.Order{
			UserID: test.UserID,
		}

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().VerifyIfCartOrderExits(test.UserID).Once().Return(test.CartOrderExits, test.CartOrderExitsError)
		mockDB.EXPECT().CreateOrder(order).Maybe().Return(test.CreateOrderError)

		// Call the service and assert the error
		err := service.CreateOrder(test.UserID)
		assert.Equal(t, test.ExpectedError, err)
	}
}

// TestUpdateOrder tests the update order use case

func TestUpdateOrder(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID  int32
		OrderID int32
		Request *request.UpdateOrderRequest

		UpdateOrderError error
		ExpectedError    error
	}{
		{
			UserID:  1,
			OrderID: 1,
			Request: &request.UpdateOrderRequest{
				State: "CART",
			},

			UpdateOrderError: nil,
			ExpectedError:    nil,
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("")
	var config = &configuration.Configuration{}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().UpdateOrderStateByIDAndUserID(test.OrderID, test.UserID, repository.StateType(test.Request.State)).Maybe().Return(test.UpdateOrderError)

		// Call the service and assert the error
		err := service.UpdateOrder(test.UserID, test.OrderID, test.Request)
		assert.Equal(t, test.ExpectedError, err)
	}
}

// TestDeleteOrder tests the delete order use case

func TestDeleteOrder(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID  int32
		OrderID int32

		DeleteOrderError error
		ExpectedError    error
	}{
		{
			UserID:  1,
			OrderID: 1,

			DeleteOrderError: nil,
			ExpectedError:    nil,
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("")
	var config = &configuration.Configuration{}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().DeleteOrderByIDAndUserID(test.OrderID, test.UserID).Once().Return(test.DeleteOrderError)

		// Call the service and assert the error
		err := service.DeleteOrder(test.OrderID, test.UserID)
		assert.Equal(t, test.ExpectedError, err)
	}
}

// TestGetOrdersByUserID tests the get orders by user id use case

func TestGetOrdersByUserID(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID int32

		Orders        []*repository.Order
		GetOrderError error
		ExpectedError error
	}{
		{
			UserID: 1,

			Orders: []*repository.Order{
				{
					ID:           1,
					UserID:       1,
					TotalPrice:   1,
					CreationDate: "1/1/2026",
					State:        repository.StateCart,
				},
			},
			GetOrderError: nil,
			ExpectedError: nil,
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("")
	var config = &configuration.Configuration{}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().GetOrdersByUserID(test.UserID).Once().Return(test.Orders, test.GetOrderError)

		var expectedResponse = []*request.GetOrderResponse{}
		for _, order := range test.Orders {
			var newOrder = &request.GetOrderResponse{
				ID:           order.ID,
				UserID:       test.UserID,
				TotalPrice:   order.TotalPrice,
				CreationDate: order.CreationDate,
				State:        string(order.State),
			}
			expectedResponse = append(expectedResponse, newOrder)
		}

		// Call the service and assert the error
		orders, err := service.GetOrdersByUserID(test.UserID)
		assert.Equal(t, expectedResponse, orders)
		assert.Equal(t, test.ExpectedError, err)
	}
}

// TestGetCartOrderByUserID tests the get order cart by user id use case

func TestGetCartOrderByUserID(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID int32

		Order         *repository.Order
		GetOrderError error
		ExpectedError error
	}{
		{
			UserID: 1,

			Order: &repository.Order{

				ID:           1,
				UserID:       1,
				TotalPrice:   1,
				CreationDate: "1/1/2026",
				State:        repository.StateCart,
			},
			GetOrderError: nil,
			ExpectedError: nil,
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("")
	var config = &configuration.Configuration{}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().GetOrderByUserIDAndState(test.UserID, repository.StateCart).Once().Return(test.Order, test.GetOrderError)

		var expectedResponse = &request.GetOrderResponse{
			ID:           test.Order.ID,
			UserID:       test.UserID,
			TotalPrice:   test.Order.TotalPrice,
			CreationDate: test.Order.CreationDate,
			State:        string(repository.StateCart),
		}

		// Call the service and assert the error
		orders, err := service.GetCartOrderByUserID(test.UserID)
		assert.Equal(t, expectedResponse, orders)
		assert.Equal(t, test.ExpectedError, err)
	}
}
