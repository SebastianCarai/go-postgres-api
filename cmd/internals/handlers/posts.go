package handlers

import (
	"data-intensive-api/cmd/internals/db"
	"data-intensive-api/cmd/internals/types/structs"
	"data-intensive-api/cmd/internals/utils"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/go-viper/mapstructure/v2"
	"github.com/jackc/pgx/v5"
)

/**
 * Get the 20 most recents post from people you follow
 */
func HomepageFeedHandler(w http.ResponseWriter, r *http.Request){

	var claims structs.JwtClaims
	mapstructure.Decode(r.Context().Value("claims"), &claims)

	// Get rows from 
	rows, queryErr := db.Pool.Query(
		r.Context(), 
		`explain (analyze, buffers) WITH feed AS MATERIALIZED (
			SELECT
				p.id,
				p.created_at
			FROM follows f
			CROSS JOIN LATERAL (
				SELECT
					p.id,
					p.created_at
				FROM posts p
				WHERE p.author = f.followee_id
				ORDER BY p.created_at DESC, p.id DESC
				LIMIT 20
			) p
			WHERE f.follower_id = $1
			ORDER BY p.created_at DESC, p.id DESC
			LIMIT 20
		)
		SELECT p.id, p.content, p.author, p.likes_count, p.comments_count
		FROM feed
		join posts p on p.id = feed.id
		order by feed.created_at desc, feed.id desc;`,
		claims.Id,
	)
	if queryErr != nil{
		log.Printf("Error while querying db: %v\n", queryErr)
		http.Error(w, "internal server error", 500)
		return
	}
	defer rows.Close()

	feed,feedErr := pgx.CollectRows(rows, pgx.RowToStructByName[structs.Post])
	if feedErr != nil{
		log.Printf("Error while converting sql rows to json: %v\n", feedErr)
		http.Error(w, "internal server error", 500)
		return
	}


	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(feed)
}



/**
* Get details of a post
*/
func PostDetailsHandler(w http.ResponseWriter, r *http.Request){
	postId := utils.GetRandomInt(1, 100000)

	var post structs.Post

	rowError := db.Pool.QueryRow(
		r.Context(), 
		"select id, author, content, likes_count, comments_count from posts where id = $1;", 
		postId,
	).Scan(&post.ID, &post.Author, &post.Content, &post.LikesCount, &post.CommentsCount)

	if rowError != nil{
		log.Printf("Error while querying post details: %v\n", rowError.Error())
		http.Error(w, "Internal Server Error", 500)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(post)
}



/**
* Create a post
*/
func NewPostHandler(w http.ResponseWriter, r *http.Request){

	var claims structs.JwtClaims
	mapstructure.Decode(r.Context().Value("claims"), &claims)


	var p structs.Post

	// Decode and validate r.Body
	if err := utils.DecodeRequestBody(w ,r ,&p); err != nil{
		var br structs.BadRequest
		if errors.As(err, &br){
			log.Printf("Error while decoding request body: %v\n", br.Msg)
			http.Error(w, br.Msg, br.Status)
			return
		}
		
		log.Printf("Error while decoding request body: %v\n", br.Msg)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	// Add post to DB
	var id int
	queryErr := db.Pool.QueryRow(
		r.Context(), 
		`insert into posts (author, content, likes_count, comments_count, created_at)
		values ($1, $2, 0, 0, now())
		returning id;`,
		claims.Id, p.Content,
	).Scan(&id)

	if queryErr != nil{
		log.Printf("Error while creating post: %v\n", queryErr)
		http.Error(w, "internal server error", 500)
		return
	}

	res := "Post successfully created with id: " + strconv.Itoa(id)
	w.WriteHeader(201)
	w.Write([]byte(res))
}