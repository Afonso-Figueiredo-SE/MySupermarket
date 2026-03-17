package util

import (
	"net/mail"
)

// ValidateEmail returns true if the email is valid.
func ValidateEmail(email string) bool {
	if _, err := mail.ParseAddress(email); err != nil {
		return false
	}

	return true
}

// ValidatePrice returns true if the price is above zero.
func ValidatePrice(price float64) bool {
	if price <= 0 {
		return false
	}

	return true
}
