package auth

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = os.Getenv("JWT_SECRET_KEY")

func CreateToken(id int, email string) (string, error){
	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256, 
		jwt.MapClaims{
			"id": id,
			"email": email,
			"exp": time.Now().Add(time.Hour * 720).Unix(),
		},
	)

	tokenString, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		return "", err
    }

	return tokenString, nil
}

func VerifyToken(requestToken string) (interface{}, error){
	token, err := jwt.Parse(requestToken, func(token *jwt.Token)(any, error){
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok{
			return nil, fmt.Errorf("Unexpected signign method: %v\n", token.Header["alg"])
		}

		return []byte(jwtSecret), nil
	})

	if err != nil{
		return nil, fmt.Errorf("Invalid token signature")
	}

	claims, ok := token.Claims.(jwt.MapClaims);

	if !ok && !token.Valid{
		return nil, fmt.Errorf("Token not valid")
	}

	return claims, nil
}