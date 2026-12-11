package main

import (
	"data-intensive-api/cmd/internals/db"
	"data-intensive-api/cmd/internals/metrics"
	"data-intensive-api/cmd/internals/routes"
	"log"
	"net/http"

	_ "net/http/pprof"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main(){

	db.ConnectDB()
	
	metrics.RegisterPoolMetrics(db.Pool)

	mux := http.NewServeMux()
	routes.SetupRoutes(mux)
	
	// Use default middlewares on all routes
	// handler := middlewares.ChainMiddlewares(mux, middlewares.Logger, middlewares.AuthMiddleware)
	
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


	/**
	* Monitor
	*/
	// go logConnectionPoolStats()
	// go func() { log.Println(http.ListenAndServe("localhost:6060", nil)) }()

	go func() {
		log.Println("Metrics server listening on port 9091")

		if err := metrics.StartServer(); err != nil {
			log.Printf("Metrics server error: %v", err)
		}
	}()

	log.Fatal(server.ListenAndServe())
}



func logConnectionPoolStats() {
	var prev *pgxpool.Stat
	for range time.Tick(time.Second) {
		s := db.Pool.Stat()
		if prev != nil {
			acquires := s.AcquireCount() - prev.AcquireCount()

			var avgWait time.Duration
			if acquires > 0 {
				avgWait = (s.AcquireDuration() - prev.AcquireDuration()) / time.Duration(acquires)
			}

			log.Printf("pool in_use=%d/%d idle=%d acquires/s=%d had_to_wait=%d avg_wait=%s",
				s.AcquiredConns(), s.MaxConns(), s.IdleConns(),
				acquires, s.EmptyAcquireCount()-prev.EmptyAcquireCount(), avgWait)
		}
		prev = s
	}
}
