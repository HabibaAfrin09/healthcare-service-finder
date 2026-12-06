package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"message": "Healthcare Service Finder API is running",
	})
}

func main() {
	err := godotenv.Load("../.env")
	if err != nil {
		log.Fatal("Could not load .env file: ", err)
	}

	err = connectDB()
	if err != nil {
		log.Fatal("Database connection failed: ", err)
	}
	defer db.Close()

	mux := http.NewServeMux()

	mux.HandleFunc("/api/health", healthHandler)
	mux.HandleFunc("/api/register", registerHandler)

	mux.HandleFunc("/api/members/search", searchMembersHandler)

	mux.HandleFunc("GET /api/hospitals", hospitalListHandler)
	mux.HandleFunc("GET /api/hospitals/{id}", hospitalDetailHandler)
	mux.Handle("/", http.FileServer(http.Dir("../frontend")))

	fmt.Println("Server running at http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
