package middlewares

import (
	"context"
	"data-intensive-api/cmd/internals/utils/auth"
	"log/slog"
	"net/http"
	"slices"
	"strings"
)

func ChainMiddlewares(handler http.Handler, middlewares ...func(http.Handler) http.Handler) http.Handler {
    for _, middleware := range slices.Backward(middlewares) {
        handler = middleware(handler)
    }
    return handler
}

func AuthMiddleware(next http.Handler) http.Handler{
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){

		// Check Authorization header
		authorizationHeader := strings.Split(r.Header.Get("Authorization"), "Bearer ")
		if len(authorizationHeader) != 2{
			slog.Error("Malformed auth token")
			http.Error(w, "Malformed auth token!", http.StatusUnauthorized)
			return
		}

		requestToken := authorizationHeader[1]

		claims, err := auth.VerifyToken(requestToken); 

		if err != nil{
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), "claims", claims)
		
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}