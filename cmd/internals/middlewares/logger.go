package middlewares

import (
	"net/http"
)

func Logger(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
		if r.URL.Path == "/favicon.ico"{
			next.ServeHTTP(w, r)
			return
		}

		// log.Printf("%v request at path: %v\n", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}