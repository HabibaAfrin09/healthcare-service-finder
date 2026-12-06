
package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"regexp"
	"strings"

	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

type RegisterRequest struct {
	FullName string `json:"full_name"`
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodPost {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req RegisterRequest

	err := json.NewDecoder(
		http.MaxBytesReader(w, r.Body, 1048576),
	).Decode(&req)

	if err != nil {
		http.Error(w, `{"error":"Invalid JSON"}`, http.StatusBadRequest)
		return
	}

	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Phone = strings.TrimSpace(req.Phone)

	if req.FullName == "" || len(req.FullName) > 100 ||
		req.Email == "" || req.Phone == "" || req.Password == "" {
		http.Error(w, `{"error":"Missing or invalid fields"}`, http.StatusBadRequest)
		return
	}

	address, err := mail.ParseAddress(req.Email)
	if err != nil || address.Address != req.Email || len(req.Email) > 150 {
		http.Error(w, `{"error":"Invalid email address"}`, http.StatusBadRequest)
		return
	}

	validPhone := regexp.MustCompile(`^01[0-9]{9}$`)
	if !validPhone.MatchString(req.Phone) {
		http.Error(w, `{"error":"Invalid phone number"}`, http.StatusBadRequest)
		return
	}

	if len(req.Password) < 8 || len(req.Password) > 72 {
		http.Error(w, `{"error":"Password must be 8 to 72 bytes"}`, http.StatusBadRequest)
		return
	}

	if req.Role != "user" && req.Role != "member" {
		http.Error(w, `{"error":"Invalid role"}`, http.StatusBadRequest)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		http.Error(w, `{"error":"Password processing failed"}`, http.StatusInternalServerError)
		return
	}

	result, err := db.ExecContext(
		r.Context(),
		`INSERT INTO users
		(full_name, email, phone, password_hash, role)
		VALUES (?, ?, ?, ?, ?)`,
		req.FullName,
		req.Email,
		req.Phone,
		string(hashedPassword),
		req.Role,
	)

	if err != nil {
		var mysqlErr *mysql.MySQLError

		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			http.Error(w, `{"error":"Email already registered"}`, http.StatusConflict)
			return
		}

		http.Error(w, `{"error":"Registration failed"}`, http.StatusInternalServerError)
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		http.Error(w, `{"error":"Could not retrieve user ID"}`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"message": "Registration successful",
		"user_id": id,
	})
}
