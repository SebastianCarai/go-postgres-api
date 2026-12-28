package main

import (
	"data-intensive-api/cmd/internals/db"
	logger "data-intensive-api/cmd/internals/logs"
	"data-intensive-api/cmd/internals/metrics"
	"data-intensive-api/cmd/internals/routes"
	"log"
	"log/slog"
	"net/http"
	"time"
)

func main(){

	logger.SetLogger()

	db.ConnectDB()

	metrics.RegisterPgxpoolMetrics(db.Pool)

	go func() {
		if err := metrics.InitServerMetrics(); err != nil {
			slog.Error(
				"Failed to start metrics endpoint on port :2112",
				"error", err.Error(),
			)
		}
	}()

	mux := http.NewServeMux()
	routes.SetupRoutes(mux)
	
	server := &http.Server{
		
		Addr: ":8080", 					  // server port
		
		ReadHeaderTimeout: 3*time.Second, // timeout for reading request headers
		
		ReadTimeout: 5*time.Second,       // timeout for reading the whole request (body included)
		
		Handler: http.TimeoutHandler(
			mux, 
			3*time.Second, 
			"Service busy",
		), 								  // define handler, and set the response writing timeout
			
		WriteTimeout: 5*time.Second,      // timeout for the whole response to be 
		// written by the server (TimeoutHAndler) and read by the client
		
		IdleTimeout: 60*time.Second,      // timeout to keep a connection open waiting for the next request 
	}

	slog.Info("Starting server on port :8080")
	log.Fatal(server.ListenAndServe())

}
