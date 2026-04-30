package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/binn/fraud-detection-api/internal/scorer"
	"github.com/binn/fraud-detection-api/internal/server"
	"github.com/binn/fraud-detection-api/internal/store"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dsn := env("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/fraud?sslmode=disable")
	mlURL := env("ML_URL", "http://localhost:9000")

	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	h := server.New(store.New(pool), scorer.New(mlURL))
	addr := env("ADDR", ":8080")
	log.Printf("fraud-detection gateway listening on %s -> ML %s", addr, mlURL)
	log.Fatal(http.ListenAndServe(addr, h))
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
