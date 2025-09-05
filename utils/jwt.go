package utils

import (
    "time"
    "strconv"
    "github.com/golang-jwt/jwt/v5"
)

var jwtKey = []byte("SECRET_KEY")

func GenerateToken(userID int) (string, error) {
    claims := &jwt.RegisteredClaims{
        Subject:   strconv.Itoa(userID),
        ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour * 24)),
    }
    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    return token.SignedString(jwtKey)
}
