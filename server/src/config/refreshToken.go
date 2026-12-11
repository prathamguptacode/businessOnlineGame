package config

import (
	"errors"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

var secret = []byte(os.Getenv("REFRESHTOKENSECRET"))

func CreateJWT(id string) (string, error) {

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"_id": id,
	})
	signedToken, err := token.SignedString(secret)

	return signedToken, err

}

func ParseJWT(tokenString string) (string, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
		return secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))

	if err != nil {
		return "", err
	}

	claims, ok := token.Claims.(jwt.MapClaims)

	if ok == false {
		return "", errors.New("Token Not Valid")
	}
	id := claims["_id"]
	if id == "" || id == nil {
		return "", errors.New("Token Not Valid")
	}

	return AnyToString(id), err
}
