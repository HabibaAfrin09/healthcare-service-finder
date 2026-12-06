package main

import (
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type AdminDocument struct {
	ID           int64     `json:"id"`
	MemberID     int64     `json:"member_id"`
	DocumentType string    `json:"document_type"`
	UploadedAt   time.Time `json:"uploaded_at"`
}

func adminMemberDocumentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	profileID, err := strconv.ParseInt(r.PathValue("profileID"), 10, 64)
	if err != nil || profileID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid profile ID"})
		return
	}

	rows, err := db.QueryContext(r.Context(), `
		SELECT id, member_id, document_type, uploaded_at
		FROM member_documents
		WHERE member_id = ?
		ORDER BY uploaded_at DESC
	`, profileID)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not retrieve documents"})
		return
	}
	defer rows.Close()

	documents := []AdminDocument{}

	for rows.Next() {
		var doc AdminDocument

		if err := rows.Scan(&doc.ID, &doc.MemberID, &doc.DocumentType, &doc.UploadedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not read documents"})
			return
		}

		documents = append(documents, doc)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not process documents"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count":     len(documents),
		"documents": documents,
	})
}

func adminDocumentDownloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	documentID, err := strconv.ParseInt(r.PathValue("documentID"), 10, 64)
	if err != nil || documentID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid document ID"})
		return
	}

	var storedPath string

	err = db.QueryRowContext(r.Context(),
		`SELECT file_path FROM member_documents WHERE id = ?`,
		documentID,
	).Scan(&storedPath)

	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Document not found"})
		return
	}

	cleanPath := filepath.Clean(filepath.FromSlash(storedPath))
	expectedPrefix := filepath.Join("uploads", "member-documents") + string(os.PathSeparator)

	if filepath.IsAbs(cleanPath) || !strings.HasPrefix(cleanPath, expectedPrefix) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Invalid document location"})
		return
	}

	filename := filepath.Base(cleanPath)
	filePath := filepath.Join("../uploads/member-documents", filename)

	file, err := os.Open(filePath)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Document file not found"})
		return
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil || !info.Mode().IsRegular() {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Document unavailable"})
		return
	}

	contentType := mime.TypeByExtension(filepath.Ext(filename))
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`inline; filename="%s"`, filename))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "private, no-store")

	http.ServeContent(w, r, filename, info.ModTime(), file)
}
