package handlers

import (
	"data-intensive-api/cmd/internals/db"
	"data-intensive-api/cmd/internals/types/structs"
	"data-intensive-api/cmd/internals/utils"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"github.com/jackc/pgx/v5/pgconn"
)

type httpError struct{
	PgErr string
	Message string
	Status int
}

func handleQueryExecError(err error) httpError{
	var pgErr *pgconn.PgError

	httpError := httpError{
		PgErr: err.Error(),
		Message: "Internal server error",
		Status: http.StatusInternalServerError,
	}


	if errors.As(err, &pgErr) && pgErr.Code == "23503"{
		if strings.Contains(pgErr.ConstraintName, "_user_") {
			httpError.Message = "User not found"
		}else if strings.Contains(pgErr.ConstraintName, "_post_"){
			httpError.Message = "Post not found"
		}
		httpError.Status = http.StatusNotFound
	}

	return httpError
}

func AddLikeHandler(w http.ResponseWriter, r *http.Request){

	// Read and decode request body (containing the post id)
	type LikeRequestBody struct{
		PostId int `json:"post_id"`
	}
	var likeReqBody LikeRequestBody
	if err := utils.DecodeRequestBody(w ,r ,&likeReqBody); err != nil{
		if br, ok := errors.AsType[structs.BadRequest](err); ok{
			http.Error(w, br.Msg, br.Status)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Read and decode jwt claims
	var claims structs.JwtClaims
	if err := mapstructure.Decode(
		r.Context().Value("claims"),
		&claims,
	); err != nil {
		http.Error(w, "Invalid claims", http.StatusUnauthorized)
		return
	}

	authorId := claims.Id
	postId := likeReqBody.PostId

	// Save into likes table 
	// and update likes_count on post
	like, err := db.Pool.Exec(
		r.Context(),
		`with ins as (
			insert into likes (user_id, post_id, created_at)
			values ($1, $2, now())
			on conflict do nothing
			returning post_id
		)
		update posts
		set likes_count = likes_count + 1
		where id in (select post_id from ins);`,
		authorId, postId,
	)

	if err != nil{
		e := handleQueryExecError(err)
		log.Printf("Error while adding new like: %v\n", e.PgErr)

		http.Error(w, e.Message, e.Status)
		return
	}

	if like.RowsAffected() == 0{
		w.WriteHeader(http.StatusOK)
		return
	}


	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Ok"))

}


func AddCommentHandler(w http.ResponseWriter, r *http.Request){
	// Read and decode request body (containing the post id and the comment body)
	type CommentReqestBody struct{
		PostId int `json:"post_id"`
		Body string `json:"body"`
	}
	var commentReqBody CommentReqestBody
	if err := utils.DecodeRequestBody(w ,r ,&commentReqBody); err != nil{
		if br, ok := errors.AsType[structs.BadRequest](err); ok{
			http.Error(w, br.Msg, br.Status)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Read and decode jwt claims
	var claims structs.JwtClaims
	if err := mapstructure.Decode(
		r.Context().Value("claims"),
		&claims,
	); err != nil {
		http.Error(w, "Invalid claims", http.StatusUnauthorized)
		return
	}

	authorId := claims.Id
	body := commentReqBody.Body
	postId := commentReqBody.PostId

	// Save into comments table 
	// and update comments_count on post
	like, err := db.Pool.Exec(
		r.Context(),
		`with ins as (
			insert into comments (user_id, post_id, body, created_at)
			values ($1, $2, $3, now())
			on conflict do nothing
			returning post_id
		)
		update posts
		set comments_count = comments_count + 1
		where id in (select post_id from ins);`,
		authorId, postId, body,
	)

	if err != nil{
		e := handleQueryExecError(err)
		log.Printf("Error while adding new comment: %v\n", e.PgErr)

		http.Error(w, e.Message, e.Status)
		return
	}

	if like.RowsAffected() == 0{
		w.WriteHeader(http.StatusOK)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Ok"))
}