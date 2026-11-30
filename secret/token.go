package secret

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func IssueToken(userId int, role string) (string, error) {
	claims := jwt.MapClaims{
		"sub":  strconv.Itoa(userId),
		"role": role,
		"exp":  time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(os.Getenv("JWT_SECRET")))
}

func ParseToken(tokenString string) (int, string, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return []byte(os.Getenv("JWT_SECRET")), nil
	}, jwt.WithValidMethods([]string{"HS256"}))
	if err != nil {
		return 0, "", err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return 0, "", fmt.Errorf("неверные данные токена")
	}
	sub, _ := claims["sub"].(string)
	userId, err := strconv.Atoi(sub)
	if err != nil {
		return 0, "", err
	}
	role, _ := claims["role"].(string)
	return userId, role, nil
}
