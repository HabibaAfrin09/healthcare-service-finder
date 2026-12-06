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

	// Health and authentication
	mux.HandleFunc("/api/health", healthHandler)
	mux.HandleFunc("/api/register", registerHandler)
	mux.HandleFunc("/api/login", loginHandler)
	mux.Handle("GET /api/me",
		authMiddleware(http.HandlerFunc(meHandler)))

	// Search
	mux.HandleFunc("/api/members/search", searchMembersHandler)

	// Hospitals
	mux.HandleFunc("GET /api/hospitals", hospitalListHandler)
	mux.HandleFunc("GET /api/hospitals/{id}", hospitalDetailHandler)

	// Public member profiles
	mux.HandleFunc("GET /api/public/members/{profileID}", publicMemberProfileHandler)

	// Member profile creation
	mux.Handle("POST /api/member/profile", authMiddleware(http.HandlerFunc(createMemberProfileHandler)))

	// Member reviews
	mux.HandleFunc("GET /api/public/members/{profileID}/reviews", listMemberReviewsHandler)
	mux.Handle("POST /api/public/members/{profileID}/reviews",
		authMiddleware(requireRole("user")(http.HandlerFunc(createMemberReviewHandler))))
	// Admin verification
	mux.Handle("GET /api/admin/verifications",
		authMiddleware(requireRole("admin")(http.HandlerFunc(adminVerificationsHandler))))
	mux.Handle("PUT /api/admin/verifications/{profileID}",
		authMiddleware(requireRole("admin")(http.HandlerFunc(adminVerificationDecisionHandler))))

	mux.Handle("/api/member/documents",
		authMiddleware(http.HandlerFunc(memberDocumentsHandler)))

	mux.Handle("/api/admin/verifications/{profileID}/documents",
		authMiddleware(requireRole("admin")(http.HandlerFunc(adminMemberDocumentsHandler))))

	mux.Handle("/api/admin/documents/{documentID}",
		authMiddleware(requireRole("admin")(http.HandlerFunc(adminDocumentDownloadHandler))))

	// Frontend
	mux.Handle("/", http.FileServer(http.Dir("../frontend")))

	fmt.Println("Server running at http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
