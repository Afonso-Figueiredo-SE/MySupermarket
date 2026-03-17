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

// TestCreateItem tests the create item use case
func TestCreateItem(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID  int32
		Request *request.CreateItemRequest

		OrderReturned        *repository.Order
		OrderReturnedError   error
		ProductReturned      *repository.Product
		ProductReturnedError error
		UpdateOrderError     error
		CreateItemError      error
		ExpectedError        error
	}{
		{
			UserID: 1,
			Request: &request.CreateItemRequest{
				OrderID:   1,
				ProductID: 1,
				Quantity:  1,
			},
			OrderReturned: &repository.Order{
				TotalPrice: 1,
			},
			OrderReturnedError: nil,
			ProductReturned: &repository.Product{
				Price: 1,
			},
			ProductReturnedError: nil,
			UpdateOrderError:     nil,
			CreateItemError:      nil,
			ExpectedError:        nil,
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("")
	var config = &configuration.Configuration{}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		var priceReturned = test.ProductReturned.Price*float64(test.Request.Quantity) + test.OrderReturned.TotalPrice
		var item = &repository.Item{
			OrderID:   test.Request.OrderID,
			ProductID: test.Request.ProductID,
			Quantity:  test.Request.Quantity,
			Price:     test.ProductReturned.Price,
		}

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().GetOrderByOrderIdAndUserID(test.Request.OrderID, test.UserID).Once().Return(test.OrderReturned, test.OrderReturnedError)
		mockDB.EXPECT().GetProductByID(test.Request.ProductID).Maybe().Return(test.ProductReturned, test.ProductReturnedError)
		mockDB.EXPECT().UpdateOrderTotalPrice(test.Request.OrderID, priceReturned).Maybe().Return(test.UpdateOrderError)
		mockDB.EXPECT().CreateItem(item).Maybe().Return(test.CreateItemError)

		// Call the service and assert the error
		err := service.CreateItem(test.UserID, test.Request)
		assert.Equal(t, test.ExpectedError, err)
	}
}

// TestUpdateItem tests the update item use case

func TestUpdateItem(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID  int32
		Request *request.UpdateItemRequest

		OrderReturned        *repository.Order
		OrderReturnedError   error
		ProductReturned      *repository.Product
		ProductReturnedError error
		ItemReturned         *repository.Item
		ItemReturnedError    error
		UpdateOrderError     error
		UpdateItemError      error
		ExpectedError        error
	}{
		{
			UserID: 1,
			Request: &request.UpdateItemRequest{
				OrderID:   1,
				ProductID: 1,
				Quantity:  1,
			},

			OrderReturned: &repository.Order{
				TotalPrice: 1,
			},
			OrderReturnedError: nil,
			ProductReturned: &repository.Product{
				Price: 1,
			},
			ProductReturnedError: nil,

			ItemReturned:      &repository.Item{},
			ItemReturnedError: nil,

			UpdateOrderError: nil,
			UpdateItemError:  nil,
			ExpectedError:    nil,
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("")
	var config = &configuration.Configuration{}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		var priceReturned = test.OrderReturned.TotalPrice - float64(test.ItemReturned.Quantity)*test.ProductReturned.Price + float64(test.Request.Quantity)*test.ProductReturned.Price
		var item = &repository.Item{
			Quantity: test.Request.Quantity,
			Price:    test.ProductReturned.Price,
		}

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().GetOrderByOrderIdAndUserID(test.Request.OrderID, test.UserID).Once().Return(test.OrderReturned, test.OrderReturnedError)
		mockDB.EXPECT().GetProductByID(test.Request.ProductID).Maybe().Return(test.ProductReturned, test.ProductReturnedError)
		mockDB.EXPECT().GetItemsByOrderIDAndProductID(test.Request.OrderID, test.Request.ProductID).Maybe().Return(test.ItemReturned, test.ItemReturnedError)
		mockDB.EXPECT().UpdateOrderTotalPrice(test.Request.OrderID, priceReturned).Maybe().Return(test.UpdateOrderError)
		mockDB.EXPECT().UpdateItem(test.Request.OrderID, test.Request.ProductID, item).Maybe().Return(test.UpdateItemError)

		// Call the service and assert the error
		err := service.UpdateItem(test.UserID, test.Request)
		assert.Equal(t, test.ExpectedError, err)
	}
}

// TestDeleteItem tests the delete item use case

func TestDeleteItem(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID    int32
		OrderID   int32
		ProductID int32

		OrderReturned        *repository.Order
		OrderReturnedError   error
		ProductReturned      *repository.Product
		ProductReturnedError error
		ItemReturned         *repository.Item
		ItemReturnedError    error
		UpdateOrderError     error
		DeleteItemError      error
		ExpectedError        error
	}{
		{
			UserID:    1,
			OrderID:   1,
			ProductID: 1,

			OrderReturned: &repository.Order{
				TotalPrice: 1,
			},
			OrderReturnedError: nil,
			ProductReturned: &repository.Product{
				Price: 1,
			},
			ProductReturnedError: nil,

			ItemReturned:      &repository.Item{},
			ItemReturnedError: nil,

			UpdateOrderError: nil,
			DeleteItemError:  nil,
			ExpectedError:    nil,
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("")
	var config = &configuration.Configuration{}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		var priceReturned = test.OrderReturned.TotalPrice - test.ProductReturned.Price*float64(test.ItemReturned.Quantity)

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().GetOrderByOrderIdAndUserID(test.OrderID, test.UserID).Once().Return(test.OrderReturned, test.OrderReturnedError)
		mockDB.EXPECT().GetProductByID(test.ProductID).Maybe().Return(test.ProductReturned, test.ProductReturnedError)
		mockDB.EXPECT().GetItemsByOrderIDAndProductID(test.OrderID, test.ProductID).Maybe().Return(test.ItemReturned, test.ItemReturnedError)
		mockDB.EXPECT().UpdateOrderTotalPrice(test.OrderID, priceReturned).Maybe().Return(test.UpdateOrderError)
		mockDB.EXPECT().DeleteItem(test.OrderID, test.ProductID).Maybe().Return(test.DeleteItemError)

		// Call the service and assert the error
		err := service.DeleteItem(test.UserID, test.OrderID, test.ProductID)
		assert.Equal(t, test.ExpectedError, err)
	}
}

// TestGetItemsByOrderID tests the delete item use case

func TestGetItemsByOrderID(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID  int32
		OrderID int32

		OrderExits         bool
		OrderExitsError    error
		ItemsReturned      []*repository.Item
		ItemsReturnedError error
		ExpectedError      error
	}{
		{
			UserID:  1,
			OrderID: 1,

			OrderExits:      true,
			OrderExitsError: nil,

			ItemsReturned: []*repository.Item{
				{
					OrderID:   1,
					ProductID: 1,
					Quantity:  1,
					Price:     1,
				},
			},
			ItemsReturnedError: nil,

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
		mockDB.EXPECT().VerifyIfOrderBelongsToUser(test.OrderID, test.UserID).Once().Return(test.OrderExits, test.OrderExitsError)
		mockDB.EXPECT().GetItemsByOrderID(test.OrderID).Maybe().Return(test.ItemsReturned, test.ItemsReturnedError)

		var expectedItems = []*request.GetItemResponse{}
		for _, item := range test.ItemsReturned {
			var newItem = &request.GetItemResponse{
				OrderID:   test.OrderID,
				ProductID: item.ProductID,
				Quantity:  item.Quantity,
				Price:     item.Price,
			}
			expectedItems = append(expectedItems, newItem)
		}

		// Call the service and assert the error
		items, err := service.GetItemsByOrderID(test.OrderID, test.UserID)
		assert.Equal(t, expectedItems, items)
		assert.Equal(t, test.ExpectedError, err)
	}
}
