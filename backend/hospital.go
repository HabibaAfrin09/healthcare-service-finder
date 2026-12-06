package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type Hospital struct {
	ID             int64   `json:"id"`
	Name           string  `json:"name"`
	HospitalType   string  `json:"hospital_type"`
	Address        string  `json:"address"`
	Phone          *string `json:"phone"`
	Email          *string `json:"email"`
	EmergencyPhone *string `json:"emergency_phone"`
	Description    *string `json:"description"`
}

func writeHospitalJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func validHospitalType(value string) bool {
	return value == "" || value == "government" || value == "private"
}

func hospitalListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeHospitalJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	hospitalType := strings.TrimSpace(r.URL.Query().Get("hospital_type"))

	if len(query) > 200 {
		writeHospitalJSON(w, http.StatusBadRequest, map[string]string{"error": "Search query is too long"})
		return
	}

	if !validHospitalType(hospitalType) {
		writeHospitalJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid hospital_type"})
		return
	}

	sqlQuery := `
        SELECT id, name, hospital_type, address, phone, email,
               emergency_phone, description
        FROM hospitals
        WHERE (? = '' OR name LIKE ? OR address LIKE ?)
          AND (? = '' OR hospital_type = ?)
        ORDER BY name
        LIMIT 100
    `

	searchTerm := "%" + query + "%"

	rows, err := db.Query(
		sqlQuery,
		query, searchTerm, searchTerm,
		hospitalType, hospitalType,
	)
	if err != nil {
		writeHospitalJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve hospitals"})
		return
	}
	defer rows.Close()

	hospitals := make([]Hospital, 0)

	for rows.Next() {
		var h Hospital
		var phone, email, emergencyPhone, description sql.NullString

		err := rows.Scan(
			&h.ID, &h.Name, &h.HospitalType, &h.Address,
			&phone, &email, &emergencyPhone, &description,
		)
		if err != nil {
			writeHospitalJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to read hospital data"})
			return
		}

		if phone.Valid {
			h.Phone = &phone.String
		}
		if email.Valid {
			h.Email = &email.String
		}
		if emergencyPhone.Valid {
			h.EmergencyPhone = &emergencyPhone.String
		}
		if description.Valid {
			h.Description = &description.String
		}

		hospitals = append(hospitals, h)
	}

	if err := rows.Err(); err != nil {
		writeHospitalJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to read hospital data"})
		return
	}

	writeHospitalJSON(w, http.StatusOK, hospitals)
}

func hospitalDetailHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeHospitalJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeHospitalJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid hospital ID"})
		return
	}

	var h Hospital
	var phone, email, emergencyPhone, description sql.NullString

	err = db.QueryRow(`
        SELECT id, name, hospital_type, address, phone, email,
               emergency_phone, description
        FROM hospitals
        WHERE id = ?
    `, id).Scan(
		&h.ID, &h.Name, &h.HospitalType, &h.Address,
		&phone, &email, &emergencyPhone, &description,
	)

	if err == sql.ErrNoRows {
		writeHospitalJSON(w, http.StatusNotFound, map[string]string{"error": "Hospital not found"})
		return
	}
	if err != nil {
		writeHospitalJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve hospital"})
		return
	}

	if phone.Valid {
		h.Phone = &phone.String
	}
	if email.Valid {
		h.Email = &email.String
	}
	if emergencyPhone.Valid {
		h.EmergencyPhone = &emergencyPhone.String
	}
	if description.Valid {
		h.Description = &description.String
	}

	writeHospitalJSON(w, http.StatusOK, h)
}
