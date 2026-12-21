package main

import (
	"context"
	"data-import-quality/internal/handler"
	"data-import-quality/internal/middleware"
	"data-import-quality/internal/repository"
	"data-import-quality/internal/service"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/data_quality?sslmode=disable"
	}
	ctx := context.Background()
	db, e := pgxpool.New(ctx, dsn)
	if e != nil {
		log.Fatal(e)
	}
	defer db.Close()
	c, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if e = db.Ping(c); e != nil {
		log.Fatalf("database connection: %v", e)
	}
	svc := service.New(repository.NewJobs(db), repository.NewRecords(db))
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}
	apiKey := os.Getenv("API_KEY")
	routes := middleware.APIKey(apiKey, handler.New(svc).Routes())
	srv := &http.Server{Addr: ":" + port, Handler: routes, ReadHeaderTimeout: 5 * time.Second}
	log.Printf("API listening on :%s", port)
	log.Fatal(srv.ListenAndServe())
}
