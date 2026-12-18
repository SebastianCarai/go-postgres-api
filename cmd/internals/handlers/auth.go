package handlers

import (
	"context"
	"data-intensive-api/cmd/internals/db"
	"data-intensive-api/cmd/internals/types/structs"
	"data-intensive-api/cmd/internals/utils"
	"data-intensive-api/cmd/internals/utils/auth"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"path/filepath"
)



func LoginHandler(w http.ResponseWriter, r *http.Request){

	myUrl, _ := url.Parse(r.RequestURI)
	params, _ := url.ParseQuery(myUrl.RawQuery)

	requestType := params.Get("type")

	
	var loginCredentials structs.LoginCredentials

	// Decode and validate login credentials
	if err := utils.DecodeRequestBody(w ,r ,&loginCredentials); err != nil{
		if br, ok := errors.AsType[structs.BadRequest](err); ok{
			slog.Error(br.Msg)
			http.Error(w, br.Msg, br.Status)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	user, err := GetUserData(loginCredentials.Email)

	if err != nil {
		slog.Error(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}else if len(user.Email) == 0 && len(user.PasswordHash) == 0{
		http.Error(w, "Incorrect email", http.StatusNotFound)
		return
	}

	match := auth.CheckPasswordHash(loginCredentials.Password, user.PasswordHash)

	if !match {
		http.Error(w, "Incorrect password", 401)
		return
	}

	// Create JWT
	jwt, err := auth.CreateToken(user.Id, user.Email)
	if err != nil{
		slog.Error(
			"Error while generating JWT", 
			slog.Int("user_id", user.Id),
			slog.String("error", err.Error()),
		)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if requestType == "token-generation" {
		path := "tests/tests/tokens.json"

		absolutePath, err := filepath.Abs(path)
		if err != nil {
			slog.Error(err.Error())
		} else {
			auth.GenerateTokens(absolutePath, jwt)
		}

	}


	w.Write([]byte(jwt))
}


type UserData struct{
	Id           int    `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"password_hash"`
}


func GetUserData(email string) (UserData, error){
	var userData UserData

	db.Pool.QueryRow(
		context.Background(), 
		"select id, email, password_hash from users where email = $1;",
		email,
	).Scan(&userData.Id, &userData.Email, &userData.PasswordHash)

	return UserData{
		Id: userData.Id,
		Email: userData.Email,
		PasswordHash: userData.PasswordHash,
	}, nil
}