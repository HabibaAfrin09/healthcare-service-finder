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

	mux.Handle("GET /api/member/profile", authMiddleware(http.HandlerFunc(getMyMemberProfileHandler)))
	mux.Handle("PUT /api/member/profile", authMiddleware(http.HandlerFunc(updateMyMemberProfileHandler)))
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

	// Diagnostic Centers
	mux.HandleFunc("GET /api/diagnostic-centers", diagnosticCenterListHandler)
	mux.HandleFunc("GET /api/diagnostic-centers/{id}", diagnosticCenterDetailHandler)

	// Admin Diagnostic Centers
	mux.Handle("POST /api/admin/diagnostic-centers",
		authMiddleware(requireRole("admin")(http.HandlerFunc(adminCreateDiagnosticCenterHandler))))
	mux.Handle("PUT /api/admin/diagnostic-centers/{id}",
		authMiddleware(requireRole("admin")(http.HandlerFunc(adminUpdateDiagnosticCenterHandler))))
	mux.Handle("POST /api/admin/diagnostic-centers/{id}/tests",
		authMiddleware(requireRole("admin")(http.HandlerFunc(adminAddDiagnosticTestPriceHandler))))

	// Emergency Services
	mux.HandleFunc("GET /api/emergency-services", emergencyServicesHandler)
	mux.HandleFunc("GET /api/emergency-services/{id}", emergencyServiceDetailHandler)

	// User Favorites
	mux.Handle("GET /api/favorites",
		authMiddleware(requireRole("user")(http.HandlerFunc(favoritesHandler))))
	mux.Handle("POST /api/favorites/{memberID}",
		authMiddleware(requireRole("user")(http.HandlerFunc(favoritesHandler))))
	mux.Handle("DELETE /api/favorites/{memberID}",
		authMiddleware(requireRole("user")(http.HandlerFunc(favoritesHandler))))

	// Frontend
	mux.Handle("/", http.FileServer(http.Dir("../frontend")))

	fmt.Println("Server running at http://localhost:8080")

	log.Fatal(http.ListenAndServe(":8080", mux))
}
