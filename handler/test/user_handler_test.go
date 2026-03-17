package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"supermarket/handler"
	"supermarket/handler/request"
	"supermarket/internal/authenticator"
	mock "supermarket/service/tests"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestCreateUser tests the create user handler
func TestCreateUser(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		Request *request.CreateUserRequest

		ExpectedCreateUserError error
		ExpectedStatusCode      int
	}{
		{
			Request: &request.CreateUserRequest{
				Email:    "example@gmail.com",
				Password: "example123",
			},

			ExpectedCreateUserError: nil,
			ExpectedStatusCode:      http.StatusCreated,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewUserHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().CreateUser(test.Request).Maybe().Return(test.ExpectedCreateUserError)

		// Create the body, request and reponse recorder
		body, err := json.Marshal(test.Request)
		if err != nil {
			t.Errorf("could not create body")
		}

		request, err := http.NewRequest(http.MethodPost, "/users", bytes.NewBuffer(body))
		if err != nil {
			t.Errorf("could not create request")
		}

		responseRecorder := httptest.NewRecorder()

		// Call the handler and assert the response
		mux.ServeHTTP(responseRecorder, request)
		assert.Equal(t, test.ExpectedStatusCode, responseRecorder.Code)
	}
}

// TestUpdateUserPassword tests the update user password handler
func TestUpdateUserPassword(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		UserRole string
		Request  *request.UpdateUserPasswordRequest

		ExpectedUpdatePasswordError error
		ExpectedStatusCode          int
	}{
		{
			UserID:   1,
			UserRole: "",
			Request: &request.UpdateUserPasswordRequest{
				NewPassword: "example123",
			},

			ExpectedUpdatePasswordError: nil,
			ExpectedStatusCode:          http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewUserHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().UpdateUserPassword(test.UserID, test.Request.NewPassword).Maybe().Return(test.ExpectedUpdatePasswordError)

		// Create the body, jwt, request and reponse recorder
		body, err := json.Marshal(test.Request)
		if err != nil {
			t.Errorf("could not create body")
		}

		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		request, err := http.NewRequest(http.MethodPut, "/users/update-password", bytes.NewBuffer(body))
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

// TestDeleteUser tests the delete user handler
func TestDeleteUser(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		UserRole string

		ExpectedDeleteUserError error
		ExpectedStatusCode      int
	}{
		{
			UserID:   1,
			UserRole: "",

			ExpectedDeleteUserError: nil,
			ExpectedStatusCode:      http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewUserHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().DeleteUser(test.UserID).Maybe().Return(test.ExpectedDeleteUserError)

		// Create the jwt, request and reponse recorder

		token, err := authencicator.GenerateJWT(test.UserID, test.UserRole)
		if err != nil {
			t.Errorf("could not create token")
		}

		request, err := http.NewRequest(http.MethodDelete, "/users", nil)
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

// TestLogin tests the login handler
func TestLogin(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID   int32
		UserRole string

		Request            *request.LoginRequest
		ExpectedLoginError error
		ExpecteResponse    *request.LoginResponse
		ExpectedStatusCode int
	}{
		{
			UserID:   1,
			UserRole: "",
			Request: &request.LoginRequest{
				Email:    "example@gmail.com",
				Password: "example",
			},
			ExpectedLoginError: nil,
			ExpecteResponse: &request.LoginResponse{
				Token: "1",
			},

			ExpectedStatusCode: http.StatusOK,
		},
	}

	// mock the service, create the authencicator and handler
	mockService := mock.NewMockServiceDriver(t)
	mux := http.NewServeMux()
	authencicator := authenticator.NewAuthenticator("secret")
	middleware := handler.NewMiddleware(authencicator)
	handler.NewUserHandler(mux, middleware, mockService)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockService.EXPECT().Login(test.Request).Maybe().Return(test.ExpecteResponse, test.ExpectedLoginError)

		// Create the body, request and reponse recorder
		body, err := json.Marshal(test.Request)
		if err != nil {
			t.Errorf("could not create body")
		}

		req, err := http.NewRequest(http.MethodPost, "/users/login", bytes.NewBuffer(body))
		if err != nil {
			t.Errorf("could not create request")
		}

		responseRecorder := httptest.NewRecorder()

		// Call the handler and assert the response
		mux.ServeHTTP(responseRecorder, req)

		loginResponse := &request.LoginResponse{}
		err = json.NewDecoder(responseRecorder.Body).Decode(loginResponse)
		if err != nil {
			t.Errorf("could not read body")
		}

		assert.Equal(t, test.ExpectedStatusCode, responseRecorder.Code)
		assert.Equal(t, test.ExpecteResponse, loginResponse)
	}
}
