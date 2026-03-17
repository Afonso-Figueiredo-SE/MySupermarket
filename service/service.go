package service

import (
	"supermarket/internal/authenticator"
	"supermarket/internal/configuration"
	"supermarket/repository"
)

type Service struct {
	databaseDriver repository.DatabaseDriver
	authenticator  *authenticator.Authenticator
	UserService
}

func NewService(config *configuration.Configuration, auth *authenticator.Authenticator, databaseDriver repository.DatabaseDriver) ServiceDriver {

	service := &Service{
		databaseDriver: databaseDriver,
		authenticator:  auth,
		UserService: UserService{
			logginAttempts:  make(map[string]int8),
			blockedDuration: config.BlockedDuration,
			maxAttempts:     config.MaxAttempts,
		},
	}
	return service
}
