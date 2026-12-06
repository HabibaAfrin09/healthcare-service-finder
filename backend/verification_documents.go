package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxDocumentSize = 5 << 20 // 5 MB
	uploadDirectory = "../uploads/member-documents"
)

type MemberDocument struct {
	ID           int64  `json:"id"`
	DocumentType string `json:"document_type"`
	UploadedAt   string `json:"uploaded_at"`
}

func getMemberProfileID(r *http.Request) (int64, error) {
	userID, err := getAuthenticatedUserID(r)
	if err != nil {
		return 0, err
	}

	var profileID int64
	err = db.QueryRowContext(
		r.Context(),
		`SELECT mp.id
		 FROM member_profiles mp
		 JOIN users u ON u.id = mp.user_id
		 WHERE mp.user_id = ? AND u.role = 'member'`,
		userID,
	).Scan(&profileID)

	if err != nil {
		return 0, err
	}

	return profileID, nil
}

func memberDocumentsHandler(w http.ResponseWriter, r *http.Request) {
	profileID, err := getMemberProfileID(r)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{
				"error": "Member profile not found. Create your profile first.",
			})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not verify member profile",
		})
		return
	}

	switch r.Method {
	case http.MethodGet:
		getMemberDocuments(w, r, profileID)
	case http.MethodPost:
		uploadMemberDocument(w, r, profileID)
	default:
		w.Header().Set("Allow", "GET, POST")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Method not allowed",
		})
	}
}

func getMemberDocuments(w http.ResponseWriter, r *http.Request, profileID int64) {
	rows, err := db.QueryContext(
		r.Context(),
		`SELECT id, document_type, uploaded_at
		 FROM member_documents
		 WHERE member_id = ?
		 ORDER BY uploaded_at DESC`,
		profileID,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not load documents",
		})
		return
	}
	defer rows.Close()

	documents := make([]MemberDocument, 0)

	for rows.Next() {
		var doc MemberDocument
		var uploadedAt sql.NullTime

		if err := rows.Scan(&doc.ID, &doc.DocumentType, &uploadedAt); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Could not read documents",
			})
			return
		}

		if uploadedAt.Valid {
			doc.UploadedAt = uploadedAt.Time.Format("2006-01-02 15:04:05")
		}

		documents = append(documents, doc)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not read documents",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"documents": documents,
	})
}

func uploadMemberDocument(w http.ResponseWriter, r *http.Request, profileID int64) {
	// Limit the complete multipart request, including form overhead.
	r.Body = http.MaxBytesReader(w, r.Body, maxDocumentSize+(1<<20))

	if err := r.ParseMultipartForm(maxDocumentSize); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid upload or file is larger than 5 MB",
		})
		return
	}

	documentType := strings.TrimSpace(r.FormValue("document_type"))
	if documentType == "" || len(documentType) > 100 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Document type is required and must be at most 100 characters",
		})
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Please select a document file",
		})
		return
	}
	defer file.Close()

	// Read the first bytes to identify the actual file type.
	header := make([]byte, 512)
	n, err := file.Read(header)
	if err != nil && err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Could not read uploaded file",
		})
		return
	}
	if n == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Uploaded file is empty",
		})
		return
	}

	contentType := http.DetectContentType(header[:n])

	var extension string
	switch contentType {
	case "application/pdf":
		extension = ".pdf"
	case "image/jpeg":
		extension = ".jpg"
	case "image/png":
		extension = ".png"
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Only PDF, JPG and PNG files are allowed",
		})
		return
	}

	// Generate a random filename; never trust the original filename.
	randomBytes := make([]byte, 16)
	if _, err := rand.Read(randomBytes); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not generate file name",
		})
		return
	}

	fileName := hex.EncodeToString(randomBytes) + extension

	if err := os.MkdirAll(uploadDirectory, 0750); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not prepare upload directory",
		})
		return
	}

	diskPath := filepath.Join(uploadDirectory, fileName)
	dst, err := os.OpenFile(diskPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not save uploaded file",
		})
		return
	}

	// Write the bytes already read, then copy the rest with a size limit.
	written, copyErr := dst.Write(header[:n])
	if copyErr == nil && written == n {
		var copied int64
		copied, copyErr = io.Copy(dst, io.LimitReader(file, maxDocumentSize+1-int64(n)))
		if copied+int64(n) > maxDocumentSize {
			copyErr = errors.New("file too large")
		}
	}

	closeErr := dst.Close()
	if copyErr != nil || closeErr != nil {
		os.Remove(diskPath)
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Could not save file or file exceeds 5 MB",
		})
		return
	}

	// Store a relative path in the database, not the absolute server path.
	relativePath := filepath.ToSlash(filepath.Join("uploads", "member-documents", fileName))

	_, err = db.ExecContext(
		r.Context(),
		`INSERT INTO member_documents (member_id, document_type, file_path)
		 VALUES (?, ?, ?)`,
		profileID,
		documentType,
		relativePath,
	)
	if err != nil {
		os.Remove(diskPath)
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not save document information",
		})
		return
	}

	// Do not expose the server's filesystem path in the response.

	writeJSON(w, http.StatusCreated, map[string]string{
		"message": "Verification document uploaded successfully",
	})
}
