package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/PremModhaOfficial/practice/rssagg/internal/database"
	_ "github.com/lib/pq"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"
)

type apiConfig struct {
	DB *database.Queries
}

func main() {
	godotenv.Load()
	portString := os.Getenv("PORT")
	DBURL := os.Getenv("DB_URL")

	if DBURL == "" {
		log.Fatal("Databse Url not found")
	}

	conn, err := sql.Open("postgres", DBURL)
	if err != nil {
		log.Fatalf("DB connection failed: %s", err)
	}

	apiCfg := apiConfig{
		DB: database.New(conn),
	}

	router := chi.NewRouter()

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"https://*", "http://*"},
		AllowedMethods: []string{"GET", "POST", "DELETE", "PUT", "OPTIONS"},
		AllowedHeaders: []string{"*"},
		ExposedHeaders: []string{"Link"},
		MaxAge:         300,
	}))

	v1Route := chi.NewRouter()
	v1Route.Get("/healthz", handlerReadiness)
	v1Route.Get("/err", handlerError)
	v1Route.Get("/users", apiCfg.handlerGetUsers)
	v1Route.Post("/users", apiCfg.handlerCreateUsers)

	router.Mount("/v1", v1Route)

	srv := &http.Server{
		Handler: router,
		Addr:    ":" + portString,
	}

	log.Printf("Server running on http:/localhost:%s", portString)
	err = srv.ListenAndServe()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(portString)
}
