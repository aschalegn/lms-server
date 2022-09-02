package internals

import (
	"errors"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gofiber/fiber/v2"
	"golang.org/x/crypto/bcrypt"
)

var (
	secretKey = []byte("secretKey")
)

func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		return "", err
	}
	return string(hash), err
}

func DencryptPassword(hash, password string) (bool, error) {
	isValid := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if isValid == nil {
		return false, isValid
	}
	return true, nil
}

func GanerateToken(data string) (string, error) {
	claimes := jwt.StandardClaims{
		Issuer:    "platfromAuth",
		Subject:   data,
		IssuedAt:  time.Now().Unix(),
		ExpiresAt: 60 * 60 * 1000 * 24 * 30,
	}
	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claimes).SignedString(secretKey)

	if err != nil {
		return "", err
	}
	return token, nil
}

func ParseJwt(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return secretKey, nil
	})
	if err != nil {
		return "", err
	}
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		return claims["sub"].(string), nil
	}
	return "", err
}

func AuthUser(c *fiber.Ctx) error {
	token := c.Get("Authorization")
	if email, err := ParseJwt(token); err != nil {
		return c.Status(401).SendString("unauthorized")
	} else {
		c.Locals("email", email)
		return c.Next()
	}
}
