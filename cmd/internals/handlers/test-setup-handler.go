package handlers

import (
	"data-intensive-api/cmd/internals/db"
	"encoding/json"
	"log"
	"net/http"
)

func TestSetupHandler(w http.ResponseWriter, r *http.Request){

	type Count struct{
		UserCount int  `json:"userCount"`
		PostCount int  `json:"postCount"`
	}

	var count Count

	err := db.Pool.QueryRow(
		r.Context(),
		`SELECT 
			COALESCE(MAX(c.reltuples) FILTER (WHERE c.relname = 'users'), 0)::bigint,
			COALESCE(MAX(c.reltuples) FILTER (WHERE c.relname = 'posts'), 0)::bigint
		FROM pg_class c
		JOIN pg_namespace n ON n.oid = c.relnamespace
		WHERE c.relname IN ('users', 'posts')
		AND n.nspname = 'public';`,
	).Scan(&count.UserCount, &count.PostCount)

	if err != nil{
		log.Printf("Error while querying number of rows for users ad posts tables: %v\n", err.Error())
		http.Error(w, err.Error(), 500)
		return
	}

	json.NewEncoder(w).Encode(count)
}