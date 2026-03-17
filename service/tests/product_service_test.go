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

// TestCreateProduct tests the create product use case

func TestCreateProduct(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		Request            *request.CreateProductRequest
		CreateProductError error
		ExpectedError      error
	}{
		{

			Request: &request.CreateProductRequest{
				Name:  "1",
				Price: 1,
			},
			CreateProductError: nil,
			ExpectedError:      nil,
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("")
	var config = &configuration.Configuration{}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		var product = &repository.Product{
			Name:  test.Request.Name,
			Price: test.Request.Price,
		}

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().CreateProduct(product).Maybe().Return(test.CreateProductError)

		// Call the service and assert the error
		err := service.CreateProduct(test.Request)
		assert.Equal(t, test.ExpectedError, err)
	}
}

// TestUpdateProduct tests the update product use case

func TestUpdateProduct(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		ProductID int32
		Request   *request.UpdateProductRequest

		UpdateProductError error
		ExpectedError      error
	}{
		{
			ProductID: 1,
			Request: &request.UpdateProductRequest{
				Name:  "1",
				Price: 1,
			},
			UpdateProductError: nil,
			ExpectedError:      nil,
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("")
	var config = &configuration.Configuration{}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		var product = &repository.Product{
			Name:  test.Request.Name,
			Price: test.Request.Price,
		}

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().UpdateProduct(test.ProductID, product).Maybe().Return(test.UpdateProductError)

		// Call the service and assert the error
		err := service.UpdateProduct(test.ProductID, test.Request)
		assert.Equal(t, test.ExpectedError, err)
	}
}

// TestDeleteProduct tests the delete product use case

func TestDeleteProduct(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		ProductID int32

		DeleteProductError error
		ExpectedError      error
	}{
		{
			ProductID: 1,

			DeleteProductError: nil,
			ExpectedError:      nil,
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("")
	var config = &configuration.Configuration{}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().DeleteProduct(test.ProductID).Once().Return(test.DeleteProductError)

		// Call the service and assert the error
		err := service.DeleteProduct(test.ProductID)
		assert.Equal(t, test.ExpectedError, err)
	}
}

// TestGetProducts tests the get products use case

func TestGetProducts(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		ProductID int32

		Products         []*repository.Product
		GetProductsError error
		ExpectedError    error
	}{
		{
			ProductID: 1,

			Products: []*repository.Product{
				{
					ID:            1,
					Name:          "1",
					Price:         1,
					StockQuantity: 1,
				},
			},
			GetProductsError: nil,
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
		mockDB.EXPECT().GetProducts().Once().Return(test.Products, test.GetProductsError)

		var expectedResponse = []*request.GetProductResponse{}
		for _, product := range test.Products {

			newProduct := &request.GetProductResponse{
				ID:            product.ID,
				Name:          product.Name,
				Price:         product.Price,
				StockQuantity: product.StockQuantity,
			}

			expectedResponse = append(expectedResponse, newProduct)
		}

		// Call the service and assert the error
		products, err := service.GetProducts()
		assert.Equal(t, expectedResponse, products)
		assert.Equal(t, test.ExpectedError, err)
	}
}
