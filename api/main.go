package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"time"

	_ "github.com/lib/pq"
)

func main() {
	// DSN - Data Source Name
	dsn := "postgres://tyzaya:password@localhost:5432/feedbackfdb?sslmode=disable"
	db, err := openDB(dsn)
	if err != nil {
		log.Fatalf("cannot open database: %v", err)
	}
	defer db.Close()

	app := &application{db: db}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /feedback", app.listFeedback)
	mux.HandleFunc("POST /feedback", app.createFeedback)
	mux.HandleFunc("GET /feedback/{id}", app.getFeedback)
	mux.HandleFunc("PUT /feedback/{id}", app.updateFeedback)
	mux.HandleFunc("DELETE /feedback/{id}", app.deleteFeedback)
	mux.HandleFunc("GET /feedback/names", app.listNames)
	mux.HandleFunc("GET /feedback/emails", app.listEmails)
	mux.HandleFunc("GET /feedback/subjects", app.listSubjects)
	mux.HandleFunc("GET /feedback/messages", app.listMessages)
	mux.HandleFunc("GET /health", app.health)

	log.Println("Starting server on :8080")
	log.Println()
	log.Println("  GET    /feedback")
	log.Println("  POST   /feedback")
	log.Println("  GET    /feedback/{id}")
	log.Println("  PUT    /feedback/{id}")
	log.Println("  DELETE /feedback/{id}")
	log.Println("  GET    /feedback/names")
	log.Println("  GET    /feedback/emails")
	log.Println("  GET    /feedback/subjects")
	log.Println("  GET    /feedback/messages")
	log.Println("  GET    /health")

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		mux.ServeHTTP(w, r)
	})

	err = http.ListenAndServe(":8080", handler)
	log.Fatal(err)
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxIdleTime(15 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err = db.PingContext(ctx)
	if err != nil {
		db.Close()
		return nil, err
	}

	log.Println("Database connection pool established")
	return db, nil
}
