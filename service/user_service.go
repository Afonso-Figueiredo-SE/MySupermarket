package service

import (
	"errors"
	"strings"
	"supermarket/handler/request"
	"supermarket/internal/util"
	"supermarket/repository"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	logginAttempts  map[string]int8
	blockedDuration int64
	maxAttempts     int8
	attemptMutex    sync.Mutex
}

// validatePassword returns true if the password has at least 6 characters.
func (s *Service) validatePassword(password string) bool {

	if strings.TrimSpace(password) == "" || len(password) < 6 {
		return false
	}

	return true
}

// CreateUser validates the email and password, hashes the password, and creates a new user in the repository.
func (s *Service) CreateUser(req *request.CreateUserRequest) error {

	if !util.ValidateEmail(req.Email) || !s.validatePassword(req.Password) {
		return errors.New("invalid data")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("Could not hash password")
	}

	var user = &repository.User{
		Email:    req.Email,
		Password: string(hash),
	}

	err = s.databaseDriver.CreateUser(user)
	if err != nil {
		return errors.New("Could not create user")
	}

	return nil
}

// UpdateUserPassword validates and hashes the new password and updates the password of a given user id
func (s *Service) UpdateUserPassword(userID int32, newPassword string) error {

	if !s.validatePassword(newPassword) {
		return errors.New("invalid data")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("Could not hash password")
	}

	err = s.databaseDriver.UpdateUserPassword(userID, string(hash))
	if err != nil {
		return errors.New("Could not update password")
	}
	return nil
}

// DeleteUser deletes a given user by id
func (s *Service) DeleteUser(userID int32) error {

	err := s.databaseDriver.DeleteUser(userID)
	if err != nil {
		return errors.New("Could not delete user")
	}
	return nil
}

// Login verifies user credentials and generates a JWT.
// If the login attempt is not successful, a counter will increase and block the login for the given email
func (s *Service) Login(req *request.LoginRequest) (*request.LoginResponse, error) {

	s.attemptMutex.Lock()
	if s.logginAttempts[req.Email] >= s.maxAttempts {
		s.attemptMutex.Unlock()
		return nil, errors.New("Could not authenticate user")
	}
	s.attemptMutex.Unlock()

	user, err := s.databaseDriver.GetUserByEmail(req.Email)
	if err != nil {
		s.handleFailedAttempt(req.Email)
		return nil, errors.New("Could not find user")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		s.handleFailedAttempt(req.Email)
		return nil, errors.New("Could not find user")
	}

	token, err := s.authenticator.GenerateJWT(user.ID, string(user.Role))
	if err != nil {
		return nil, errors.New("Could not generate token")
	}

	var response = &request.LoginResponse{
		Token: token,
	}

	return response, nil
}

// handleFailedAttempt increments the attempt counter for the given email
// and in case the number of maximum attempts is reached, a timer will start to unblock the login for the given email
func (s *Service) handleFailedAttempt(email string) {

	s.attemptMutex.Lock()
	s.logginAttempts[email]++
	defer s.attemptMutex.Unlock()

	if s.logginAttempts[email] == s.maxAttempts {
		go s.blockedTimer(email)
	}
}

// blockedTimer waits for a certain ammount of time and then deletes the attempt counter for the given email
func (s *Service) blockedTimer(email string) {

	time.Sleep(time.Duration(s.blockedDuration) * time.Second)

	s.attemptMutex.Lock()
	defer s.attemptMutex.Unlock()
	delete(s.logginAttempts, email)
}
