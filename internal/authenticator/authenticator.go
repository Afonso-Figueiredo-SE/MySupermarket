package authenticator

import (
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
)

type AuthenticatorClaims struct {
	jwt.RegisteredClaims
	Role   string `json:"role"`
	UserID int32  `json:"userID"`
}

type Authenticator struct {
	secretKey string
}

func NewAuthenticator(key string) *Authenticator {
	return &Authenticator{
		secretKey: key,
	}
}

// GenerateJWT generates a JWT token.
// The token contains the issuer, expiration time, issued at time, and user role.
func (a *Authenticator) GenerateJWT(userID int32, userRole string) (string, error) {

	var claims = &AuthenticatorClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "supermarket",
			ExpiresAt: jwt.NewNumericDate(time.Now().UTC().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now().UTC()),
		},
		Role:   userRole,
		UserID: userID,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString([]byte(a.secretKey))
}

// validateJWT validates the provided JWT token string and returns the claims if valid.
func (a *Authenticator) ValidateJWT(tokenString string) (*AuthenticatorClaims, error) {

	var claims = &AuthenticatorClaims{}
	_, err := jwt.ParseWithClaims(tokenString, claims, func(t *jwt.Token) (any, error) {
		return []byte(a.secretKey), nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil {
		return nil, err
	}

	return claims, nil
}
