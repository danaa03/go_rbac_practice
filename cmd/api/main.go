package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/danaa03/go_rbac_practice/internal/config"
	"github.com/danaa03/go_rbac_practice/internal/db"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"
)

func main() {

	_ = godotenv.Load()
	cfg := config.Load()
	database := db.Connect(cfg.DatabaseURL)
	defer database.Close()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Get("/health", func(w http.ResponseWriter, r *http.Request){
		w.WriteHeader(http.StatusOK)
        fmt.Fprintln(w, "ok")
	})


    log.Println("server starting on :8080")
    log.Fatal(http.ListenAndServe(":8080", r))

}
