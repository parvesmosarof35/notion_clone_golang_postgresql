package utils

import (
	"fmt"
	"notion-app/config"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID int `json:"user_id"`
	jwt.RegisteredClaims
}

func GenerateToken(userID int, isAccess bool) (string, error) {
	secret := config.GetEnv("JWT_ACCESS_SECRET", "")
	expiresIn := 240 * time.Hour // Simplified 10 days
	if !isAccess {
		secret = config.GetEnv("JWT_REFRESH_SECRET", "")
		expiresIn = 720 * time.Hour // 30 days
	}

	claims := &Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ValidateToken(tokenString string, isAccess bool) (*Claims, error) {
	secret := config.GetEnv("JWT_ACCESS_SECRET", "")
	if !isAccess {
		secret = config.GetEnv("JWT_REFRESH_SECRET", "")
	}

	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})
	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}
	return nil, fmt.Errorf("invalid token")
}
