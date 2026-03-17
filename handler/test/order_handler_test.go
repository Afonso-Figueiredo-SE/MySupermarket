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
	"supermarket/repository"
	mock "supermarket/service/tests"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestCreateOrder tests the create order handler
func TestCreateOrder(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		UserRole string

		ExpectedCreateOrderError error
		ExpectedStatusCode       int
	}{
		{
			UserID:   1,
			UserRole: "",

			ExpectedCreateOrderError: nil,
			ExpectedStatusCode:       http.StatusCreated,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewOrderHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().CreateOrder(test.UserID).Maybe().Return(test.ExpectedCreateOrderError)

		// Create the jwt, request and reponse recorder
		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		request, err := http.NewRequest(http.MethodPost, "/orders", nil)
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

// TestUpdateOrder tests the update order handler
func TestUpdateOrder(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		OrderID  int32
		UserRole string
		Request  *request.UpdateOrderRequest

		ExpectedUpdateOrderError error
		ExpectedStatusCode       int
	}{
		{
			UserID:   1,
			OrderID:  1,
			UserRole: "",
			Request: &request.UpdateOrderRequest{
				State: string(repository.StatePaid),
			},

			ExpectedUpdateOrderError: nil,
			ExpectedStatusCode:       http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewOrderHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().UpdateOrder(test.UserID, test.OrderID, test.Request).Maybe().Return(test.ExpectedUpdateOrderError)

		// Create the body, jwt, request and reponse recorder
		body, err := json.Marshal(test.Request)
		if err != nil {
			t.Errorf("could not create body")
		}

		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		request, err := http.NewRequest(http.MethodPut, "/orders/"+strconv.FormatInt(int64(test.OrderID), 10), bytes.NewBuffer(body))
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

// TestDeleteOrder tests the delete order handler
func TestDeleteOrder(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		OrderID  int32
		UserRole string

		ExpectedDeleteOrderError error
		ExpectedStatusCode       int
	}{
		{
			UserID:   1,
			UserRole: "",

			ExpectedDeleteOrderError: nil,
			ExpectedStatusCode:       http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewOrderHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().DeleteOrder(test.OrderID, test.UserID).Maybe().Return(test.ExpectedDeleteOrderError)

		// Create the jwt, request and reponse recorder

		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		request, err := http.NewRequest(http.MethodDelete, "/orders/"+strconv.FormatInt(int64(test.OrderID), 10), nil)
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

// TestGetOrders tests the get orders handler
func TestGetOrders(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		UserRole string

		Orders              []*request.GetOrderResponse
		ExpectedOrdersError error
		ExpectedStatusCode  int
	}{
		{
			UserID:   1,
			UserRole: "",
			Orders: []*request.GetOrderResponse{
				{
					ID:           1,
					UserID:       1,
					TotalPrice:   1,
					CreationDate: "1/1/2020",
					State:        string(repository.StateCart),
				},
			},

			ExpectedOrdersError: nil,
			ExpectedStatusCode:  http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewOrderHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().GetOrdersByUserID(test.UserID).Maybe().Return(test.Orders, test.ExpectedOrdersError)

		// Create the jwt, request and reponse recorder
		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		req, err := http.NewRequest(http.MethodGet, "/orders", nil)
		if err != nil {
			t.Errorf("could not create request")
		}

		req.Header.Add("Authorization", "Bearer "+token)
		responseRecorder := httptest.NewRecorder()

		// Call the handler and assert the response
		mux.ServeHTTP(responseRecorder, req)

		ordersResponse := []*request.GetOrderResponse{}
		err = json.NewDecoder(responseRecorder.Body).Decode(&ordersResponse)
		if err != nil {
			t.Errorf("could not read body")
		}

		assert.Equal(t, test.ExpectedStatusCode, responseRecorder.Code)
		assert.Equal(t, test.Orders, ordersResponse)
	}
}

// TestGetCartOrder tests the get cart order handler
func TestGetCartOrder(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		UserRole string

		Order              *request.GetOrderResponse
		ExpectedOrderError error
		ExpectedStatusCode int
	}{
		{
			UserID:   1,
			UserRole: "",
			Order: &request.GetOrderResponse{

				ID:           1,
				UserID:       1,
				TotalPrice:   1,
				CreationDate: "1/1/2020",
				State:        string(repository.StateCart),
			},

			ExpectedOrderError: nil,
			ExpectedStatusCode: http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewOrderHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().GetCartOrderByUserID(test.UserID).Maybe().Return(test.Order, test.ExpectedOrderError)

		// Create the jwt, request and reponse recorder
		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		req, err := http.NewRequest(http.MethodGet, "/orders/cart", nil)
		if err != nil {
			t.Errorf("could not create request")
		}

		req.Header.Add("Authorization", "Bearer "+token)
		responseRecorder := httptest.NewRecorder()

		// Call the handler and assert the response
		mux.ServeHTTP(responseRecorder, req)

		ordersResponse := &request.GetOrderResponse{}
		err = json.NewDecoder(responseRecorder.Body).Decode(ordersResponse)
		if err != nil {
			t.Errorf("could not read body")
		}

		assert.Equal(t, test.ExpectedStatusCode, responseRecorder.Code)
		assert.Equal(t, test.Order, ordersResponse)
	}
}
