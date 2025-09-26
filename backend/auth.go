package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"os"
	"time"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret []byte

func init() {
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "dev-secret-change-me"
	}
	jwtSecret = []byte(secret)
}

func hashPassword(pw string) string {
	h := sha256.Sum256([]byte(pw))
	return hex.EncodeToString(h[:])
}

func createToken(userID int) (string, error) {
	claims := jwt.MapClaims{
		"uid": userID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString(jwtSecret)
}

func parseTokenFromHeader(r *http.Request) (int, error) {
	auth := r.Header.Get("Authorization")
	if auth == "" {
		return 0, errors.New("missing Authorization header")
	}
	// Expect: Bearer <token>
	parts := strings.Split(auth, " ")
	if len(parts) != 2 {
		return 0, errors.New("invalid auth header")
	}
	tkn := parts[1]
	parsed, err := jwt.Parse(tkn, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtSecret, nil
	})
	if err != nil || !parsed.Valid {
		return 0, errors.New("invalid token")
	}
	claims := parsed.Claims.(jwt.MapClaims)
	uidf := int(claims["uid"].(float64))
	return uidf, nil
}