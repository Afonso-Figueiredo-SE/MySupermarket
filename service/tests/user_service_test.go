package test

import (
	"errors"
	"supermarket/handler/request"
	"supermarket/internal/authenticator"
	"supermarket/internal/configuration"
	"supermarket/repository"
	"supermarket/service"
	"testing"

	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

// TestDeleteUser tests the delete user use case

func TestDeleteUser(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		UserID          int32
		DeleteUserError error
		ExpectedError   error
	}{
		{
			UserID:          1,
			DeleteUserError: nil,
			ExpectedError:   nil,
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("")
	var config = &configuration.Configuration{}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().DeleteUser(test.UserID).Once().Return(test.DeleteUserError)

		// Call the service and assert the error
		err := service.DeleteUser(test.UserID)
		assert.Equal(t, test.ExpectedError, err)
	}
}

// TestLogin tests the login use case

func TestLogin(t *testing.T) {

	// tests contains information necessary to run all tests
	tests := []struct {
		Request        *request.LoginRequest
		PasswordToHash string
		User           *repository.User
		GetUserError   error
		ExpectedError  error
	}{
		{
			Request: &request.LoginRequest{
				Email:    "example@gmail.com",
				Password: "example",
			},
			PasswordToHash: "example",
			User: &repository.User{
				ID:    1,
				Email: "example@gmail.com",
				Role:  "",
			},
			GetUserError:  nil,
			ExpectedError: nil,
		},
		{
			Request: &request.LoginRequest{
				Email:    "example@gmail.com",
				Password: "wrong",
			},
			PasswordToHash: "example",
			User: &repository.User{
				ID:    1,
				Email: "example@gmail.com",
				Role:  "",
			},
			GetUserError:  nil,
			ExpectedError: errors.New("Could not find user"),
		},
	}

	// mock the database and initialize the service, authenticator and configurations
	mockDB := repository.NewMockDatabaseDriver(t)
	authencicator := authenticator.NewAuthenticator("secret")
	var config = &configuration.Configuration{
		MaxAttempts:     1,
		BlockedDuration: 1,
	}
	service := service.NewService(config, authencicator, mockDB)

	for _, test := range tests {

		// Generate The password that is supposed to be saved in the database
		hash, err := bcrypt.GenerateFromPassword([]byte(test.PasswordToHash), bcrypt.DefaultCost)
		if err != nil {
			t.Errorf("could not calculate hash")
		}
		test.User.Password = string(hash)

		// Define methods to be called by the mock and the expected results
		mockDB.EXPECT().GetUserByEmail(test.Request.Email).Maybe().Return(test.User, test.GetUserError)

		var expectedResponse *request.LoginResponse = nil
		if test.ExpectedError == nil {
			token, err := authencicator.GenerateJWT(test.User.ID, string(test.User.Role))
			if err != nil {
				t.Errorf("could not generate token")
			}
			expectedResponse = &request.LoginResponse{
				Token: token,
			}
		}

		// Call the service and assert the error
		response, err := service.Login(test.Request)
		assert.Equal(t, expectedResponse, response)
		assert.Equal(t, test.ExpectedError, err)
	}
}
