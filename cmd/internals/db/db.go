package db

import (
	"context"
	"log"
	"os"
	"time"

	pgxpool "github.com/jackc/pgx/v5/pgxpool"
)

var Pool *pgxpool.Pool

func ConnectDB(){
	ctx := context.Background()


	connString := os.Getenv("POSTGRES_URL")

	config, err := pgxpool.ParseConfig(connString)

	if err != nil{
		log.Printf("Error while parsing connection string: %v\n", err)
		log.Fatal(err)
	}

    // --- Connection limits ---
    config.MaxConns = 20
    config.MinConns = 8

    config.MaxConnIdleTime = 5 * time.Minute // Idle (inactive) connections older than this are closed

    // --- Lifetime management ---
    config.MaxConnLifetime = 30 * time.Minute     // Maximum age of a connection before it is closed and replaced
    config.MaxConnLifetimeJitter = 5 * time.Minute // Adds a random offset to each connection's lifetime. Prevents all connections from recycling simultaneously

    // --- Health checks ---
    config.HealthCheckPeriod = 30 * time.Second // background ping interval

	pool, err := pgxpool.NewWithConfig(ctx, config)

	if err != nil{
		log.Printf("Error while connecting to DB: %v\n", err)
		pool.Close()
	}

	Pool = pool
}