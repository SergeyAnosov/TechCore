package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

func main() {

	serverHost := os.Getenv("SERVER_HOST")
	severPort := os.Getenv("SERVER_PORT")

	mux := http.NewServeMux()
	mux.HandleFunc("/", requestHandler)
	fmt.Println("Starting server...")

	err := http.ListenAndServe(serverHost+":"+severPort, mux)
	if err != nil {
		panic(err)
	}
}

func requestHandler(responseWriter http.ResponseWriter, request *http.Request) {
	fmt.Printf("Request: %s %s\n", request.Method, request.URL.Path)

	ctx := context.Background()

	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")
	dbUser := os.Getenv("DB_USER")
	dbPassword := os.Getenv("DB_PWD")

	// Отладочный вывод
	fmt.Printf("DB Connection info:\n")
	fmt.Printf("  Host: %s\n", dbHost)
	fmt.Printf("  Port: %s\n", dbPort)
	fmt.Printf("  User: %s\n", dbUser)
	fmt.Printf("  Password length: %d\n", len(dbPassword))
	fmt.Printf("  Database: %s\n", dbName)

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
		dbUser, dbPassword, dbHost, dbPort, dbName)

	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		log.Printf("не удалось подключиться к БД: %v", err)
		http.Error(responseWriter, "Database connection error", http.StatusInternalServerError)
		return
	}
	defer conn.Close(context.Background())

	sql := "INSERT INTO visits (created_at) VALUES ($1)"
	_, err = conn.Exec(context.Background(), sql, time.Now())

	sqlSelect := "SELECT id FROM visits ORDER BY id DESC LIMIT 1"
	row := conn.QueryRow(context.Background(), sqlSelect)
	var id int64
	err = row.Scan(&id)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Fprintf(responseWriter, "Hello! I have been visited %v times", id)
}
