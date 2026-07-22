package jwtx

import (
	"time"

	"github.com/dgrijalva/jwt-go"
)

func GenToken(uid int64, exp time.Time, signKey string) (string, error) {
	claims := jwt.MapClaims{
		"uid": uid,
		"exp": exp.Unix(),
		"iat": time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenstring, err := token.SignedString([]byte(signKey))

	if err != nil {
		return "", err
	}

	return tokenstring, nil
}
