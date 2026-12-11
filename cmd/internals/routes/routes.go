package routes

import (
	"data-intensive-api/cmd/internals/handlers"
	"data-intensive-api/cmd/internals/metrics"
	"data-intensive-api/cmd/internals/middlewares"
	"net/http"
)



func SetupRoutes(mux *http.ServeMux){
	// 404
	mux.HandleFunc("GET /", handlers.PageNotFoundHandler)

	// Test setup
	mux.HandleFunc("GET /test-setup", handlers.TestSetupHandler)

	// Auth
	mux.HandleFunc("POST /auth/login", handlers.LoginHandler)


	// Homepage feed
	mux.Handle(
		"GET /feed",
		metrics.InstrumentHandler(
			"/feed",
			middlewares.AuthMiddleware(http.HandlerFunc(handlers.HomepageFeedHandler)),
		),
	)

	// Posts
	mux.HandleFunc("GET /posts", handlers.PostDetailsHandler)
	mux.Handle("POST /posts", middlewares.AuthMiddleware(http.HandlerFunc(handlers.NewPostHandler)))


	// Likes and Comments
	mux.Handle("POST /posts/likes", middlewares.AuthMiddleware(http.HandlerFunc(handlers.AddLikeHandler)))
	mux.Handle("POST /posts/comments", middlewares.AuthMiddleware(http.HandlerFunc(handlers.AddCommentHandler)))
}