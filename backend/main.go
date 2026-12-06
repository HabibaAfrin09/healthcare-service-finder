package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/joho/godotenv"
)

func healthHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Method not allowed",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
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
	mux.HandleFunc("/api/login", loginHandler)

	mux.HandleFunc(
		"/api/public/members/{profileID}",
		publicMemberProfileHandler,
	)

	mux.Handle(
		"/api/member/profile",
		authMiddleware(http.HandlerFunc(memberProfileHandler)),
	)

	mux.Handle(
		"/api/member/documents",
		authMiddleware(requireRole("member")(
			http.HandlerFunc(memberDocumentsHandler),
		)),
	)

	mux.Handle(
		"/api/me",
		authMiddleware(http.HandlerFunc(meHandler)),
	)

	mux.Handle(
		"/api/admin/test",
		authMiddleware(
			requireRole("admin")(
				http.HandlerFunc(adminTestHandler),
			),
		),
	)

	mux.Handle(
		"/api/admin/verifications",
		authMiddleware(requireRole("admin")(
			http.HandlerFunc(adminVerificationsHandler),
		)),
	)

	mux.Handle(
		"/api/admin/verifications/{profileID}",
		authMiddleware(requireRole("admin")(
			http.HandlerFunc(adminVerificationDecisionHandler),
		)),
	)

	mux.Handle(
		"/api/admin/verifications/{profileID}/documents",
		authMiddleware(requireRole("admin")(
			http.HandlerFunc(adminMemberDocumentsHandler),
		)),
	)

	mux.Handle(
		"/api/admin/documents/{documentID}",
		authMiddleware(requireRole("admin")(
			http.HandlerFunc(adminDocumentDownloadHandler),
		)),
	)

	mux.Handle("/", http.FileServer(http.Dir("../frontend")))

	fmt.Println("Server running at http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
