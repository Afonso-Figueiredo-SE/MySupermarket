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

// TestCreateItem tests the create item handler
func TestCreateItem(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		UserRole string
		Request  *request.CreateItemRequest

		ExpectedCreateItemError error
		ExpectedStatusCode      int
	}{
		{
			UserID:   1,
			UserRole: "",
			Request: &request.CreateItemRequest{
				OrderID:   1,
				ProductID: 1,
				Quantity:  1,
			},

			ExpectedCreateItemError: nil,
			ExpectedStatusCode:      http.StatusCreated,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewItemHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().CreateItem(test.UserID, test.Request).Maybe().Return(test.ExpectedCreateItemError)

		// Create the body, jwt request and reponse recorder
		body, err := json.Marshal(test.Request)
		if err != nil {
			t.Errorf("could not create body")
		}

		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		request, err := http.NewRequest(http.MethodPost, "/items", bytes.NewBuffer(body))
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

// TestUpdateItem tests the update item handler
func TestUpdateItem(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		UserRole string
		Request  *request.UpdateItemRequest

		ExpectedUpdateItemError error
		ExpectedStatusCode      int
	}{
		{
			UserID:   1,
			UserRole: "",
			Request: &request.UpdateItemRequest{
				OrderID:   1,
				ProductID: 1,
				Quantity:  1,
			},

			ExpectedUpdateItemError: nil,
			ExpectedStatusCode:      http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewItemHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().UpdateItem(test.UserID, test.Request).Maybe().Return(test.ExpectedUpdateItemError)

		// Create the body, jwt, request and reponse recorder
		body, err := json.Marshal(test.Request)
		if err != nil {
			t.Errorf("could not create body")
		}

		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		request, err := http.NewRequest(http.MethodPut, "/items", bytes.NewBuffer(body))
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

// TestDeleteItem tests the delete item handler
func TestDeleteItem(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		UserRole string
		Request  *request.DeleteItemRequest

		ExpectedDeleteItemError error
		ExpectedStatusCode      int
	}{
		{
			UserID:   1,
			UserRole: "",
			Request: &request.DeleteItemRequest{
				OrderID:   1,
				ProductID: 1,
			},

			ExpectedDeleteItemError: nil,
			ExpectedStatusCode:      http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewItemHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().DeleteItem(test.UserID, test.Request.OrderID, test.Request.ProductID).Maybe().Return(test.ExpectedDeleteItemError)

		// Create the body, jwt, request and reponse recorder
		body, err := json.Marshal(test.Request)
		if err != nil {
			t.Errorf("could not create body")
		}

		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		request, err := http.NewRequest(http.MethodPost, "/items/delete", bytes.NewBuffer(body))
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

// TestGetItemsByOrderID tests the get items by order id handler
func TestGetItemsByOrderID(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		OrderID  int32
		UserRole string

		Items              []*request.GetItemResponse
		ExpectedItemsError error
		ExpectedStatusCode int
	}{
		{
			UserID:   1,
			OrderID:  1,
			UserRole: "",
			Items: []*request.GetItemResponse{
				{
					OrderID:   1,
					ProductID: 1,
					Quantity:  1,
					Price:     1,
				},
			},

			ExpectedItemsError: nil,
			ExpectedStatusCode: http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewItemHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().GetItemsByOrderID(test.OrderID, test.UserID).Maybe().Return(test.Items, test.ExpectedItemsError)

		// Create the jwt, request and reponse recorder
		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		req, err := http.NewRequest(http.MethodGet, "/items/"+strconv.FormatInt(int64(test.OrderID), 10), nil)
		if err != nil {
			t.Errorf("could not create request")
		}

		req.Header.Add("Authorization", "Bearer "+token)
		responseRecorder := httptest.NewRecorder()

		// Call the handler and assert the response
		mux.ServeHTTP(responseRecorder, req)

		itemsResponse := []*request.GetItemResponse{}
		err = json.NewDecoder(responseRecorder.Body).Decode(&itemsResponse)
		if err != nil {
			t.Errorf("could not read body")
		}

		assert.Equal(t, test.ExpectedStatusCode, responseRecorder.Code)
		assert.Equal(t, test.Items, itemsResponse)
	}
}
