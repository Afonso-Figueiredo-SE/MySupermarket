package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"supermarket/handler"
	"supermarket/handler/request"
	"supermarket/internal/authenticator"
	mock "supermarket/service/tests"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestCreateProduct tests the create product handler
func TestCreateProduct(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		UserRole string
		Request  *request.CreateProductRequest

		ExpectedCreateProductError error
		ExpectedStatusCode         int
	}{
		{
			UserID:   1,
			UserRole: "ADMIN",
			Request: &request.CreateProductRequest{
				Name:  "1",
				Price: 1,
			},

			ExpectedCreateProductError: nil,
			ExpectedStatusCode:         http.StatusCreated,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewProductHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().CreateProduct(test.Request).Maybe().Return(test.ExpectedCreateProductError)

		// Create the body, jwt request and reponse recorder
		body, err := json.Marshal(test.Request)
		if err != nil {
			t.Errorf("could not create body")
		}

		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		request, err := http.NewRequest(http.MethodPost, "/products", bytes.NewBuffer(body))
		if err != nil {
			t.Errorf("could not create request")
		}

		request.Header.Add("Authorization", "Bearer "+token)
		responseRecorder := httptest.NewRecorder()

		// Call the handler and assert the response
		mux.ServeHTTP(responseRecorder, request)
		assert.Equal(t, test.ExpectedStatusCode, responseRecorder.Code)
	}
}

// TestUpdateProduct tests the update product handler
func TestUpdateProduct(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID    int32
		ProductID int32
		UserRole  string
		Request   *request.UpdateProductRequest

		ExpectedUpdateProductError error
		ExpectedStatusCode         int
	}{
		{
			UserID:   1,
			UserRole: "ADMIN",
			Request: &request.UpdateProductRequest{
				Name:  "1",
				Price: 1,
			},

			ExpectedUpdateProductError: nil,
			ExpectedStatusCode:         http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewProductHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().UpdateProduct(test.ProductID, test.Request).Maybe().Return(test.ExpectedUpdateProductError)

		// Create the body, jwt, request and reponse recorder
		body, err := json.Marshal(test.Request)
		if err != nil {
			t.Errorf("could not create body")
		}

		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		request, err := http.NewRequest(http.MethodPut, "/products/"+strconv.FormatInt(int64(test.ProductID), 10), bytes.NewBuffer(body))
		if err != nil {
			t.Errorf("could not create request")
		}

		request.Header.Add("Authorization", "Bearer "+token)
		responseRecorder := httptest.NewRecorder()

		// Call the handler and assert the response
		mux.ServeHTTP(responseRecorder, request)
		assert.Equal(t, test.ExpectedStatusCode, responseRecorder.Code)
	}
}

// TestDeleteProduct tests the delete product handler
func TestDeleteProduct(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID    int32
		ProductID int32
		UserRole  string

		ExpectedDeleteProductError error
		ExpectedStatusCode         int
	}{
		{
			UserID:    1,
			ProductID: 1,
			UserRole:  "ADMIN",

			ExpectedDeleteProductError: nil,
			ExpectedStatusCode:         http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewProductHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().DeleteProduct(test.ProductID).Maybe().Return(test.ExpectedDeleteProductError)

		// Create the jwt, request and reponse recorder

		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		request, err := http.NewRequest(http.MethodDelete, "/products/"+strconv.FormatInt(int64(test.ProductID), 10), nil)
		if err != nil {
			t.Errorf("could not create request")
		}

		request.Header.Add("Authorization", "Bearer "+token)
		responseRecorder := httptest.NewRecorder()

		// Call the handler and assert the response
		mux.ServeHTTP(responseRecorder, request)
		assert.Equal(t, test.ExpectedStatusCode, responseRecorder.Code)
	}
}

// TestGetProducts tests the get products handler
func TestGetProducts(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		OrderID  int32
		UserRole string

		Products              []*request.GetProductResponse
		ExpectedProductsError error
		ExpectedStatusCode    int
	}{
		{
			UserID:   1,
			OrderID:  1,
			UserRole: "",
			Products: []*request.GetProductResponse{
				{
					ID:            1,
					Name:          "1",
					Price:         1,
					StockQuantity: 1,
				},
			},

			ExpectedProductsError: nil,
			ExpectedStatusCode:    http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewProductHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().GetProducts().Maybe().Return(test.Products, test.ExpectedProductsError)

		// Create the jwt, request and reponse recorder
		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		req, err := http.NewRequest(http.MethodGet, "/products", nil)
		if err != nil {
			t.Errorf("could not create request")
		}

		req.Header.Add("Authorization", "Bearer "+token)
		responseRecorder := httptest.NewRecorder()

		// Call the handler and assert the response
		mux.ServeHTTP(responseRecorder, req)

		productsResponse := []*request.GetProductResponse{}
		err = json.NewDecoder(responseRecorder.Body).Decode(&productsResponse)
		if err != nil {
			t.Errorf("could not read body")
		}

		assert.Equal(t, test.ExpectedStatusCode, responseRecorder.Code)
		assert.Equal(t, test.Products, productsResponse)
	}
}
