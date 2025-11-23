package adapter

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

type JWTGenerator struct {
	secretKey []byte
}

func NewJWTGenerator(secretKey []byte) *JWTGenerator {
	return &JWTGenerator{secretKey: secretKey}
}

func (j *JWTGenerator) GenerateAccessToken(username string) (string, error) {
	claims := jwt.MapClaims{
		"username": username,
		"exp":      time.Now().Add(time.Minute * 15).Unix(),
	}

	signature := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return signature.SignedString(j.secretKey)
}

func (j *JWTGenerator) ValidateToken(tokenStr string) (jwt.Claims, error) {
	if tokenStr == "" {
		return nil, errors.New("token is empty")
	}

	tokenParsed, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return j.secretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if !tokenParsed.Valid {
		return nil, errors.New("invalid token")
	}

	claims, ok := tokenParsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("cannot parse claims")
	}

	return claims, nil
}
