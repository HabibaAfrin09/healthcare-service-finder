package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type DiagnosticCenter struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Address     string  `json:"address"`
	District    *string `json:"district"`
	Phone       *string `json:"phone"`
	Email       *string `json:"email"`
	Description *string `json:"description"`
}

type DiagnosticTest struct {
	ID          int64   `json:"id"`
	TestName    string  `json:"test_name"`
	Description *string `json:"description"`
	Price       float64 `json:"price"`
}

func writeDiagnosticJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func diagnosticCenterListHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeDiagnosticJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	district := strings.TrimSpace(r.URL.Query().Get("district"))

	if len(q) > 200 || len(district) > 100 {
		writeDiagnosticJSON(w, http.StatusBadRequest, map[string]string{"error": "Search query is too long"})
		return
	}

	term := "%" + q + "%"
	districtTerm := "%" + district + "%"

	rows, err := db.Query(`
        SELECT DISTINCT dc.id, dc.name, dc.address,
               dc.district, dc.phone, dc.email, dc.description
        FROM diagnostic_centers dc
        LEFT JOIN center_tests ct ON ct.center_id = dc.id
        LEFT JOIN diagnostic_tests dt ON dt.id = ct.test_id
        WHERE (? = '' OR dc.name LIKE ? OR dc.address LIKE ? OR dt.test_name LIKE ?)
          AND (? = '' OR dc.district LIKE ?)
        ORDER BY dc.name
        LIMIT 100
    `, q, term, term, term, district, districtTerm)

	if err != nil {
		writeDiagnosticJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve diagnostic centers"})
		return
	}
	defer rows.Close()

	centers := make([]DiagnosticCenter, 0)

	for rows.Next() {
		var c DiagnosticCenter
		var districtValue, phone, email, description sql.NullString

		if err := rows.Scan(
			&c.ID, &c.Name, &c.Address,
			&districtValue, &phone, &email, &description,
		); err != nil {
			writeDiagnosticJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to read diagnostic center"})
			return
		}

		if districtValue.Valid {
			c.District = &districtValue.String
		}
		if phone.Valid {
			c.Phone = &phone.String
		}
		if email.Valid {
			c.Email = &email.String
		}
		if description.Valid {
			c.Description = &description.String
		}

		centers = append(centers, c)
	}

	if err := rows.Err(); err != nil {
		writeDiagnosticJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to read diagnostic centers"})
		return
	}

	writeDiagnosticJSON(w, http.StatusOK, centers)
}

func diagnosticCenterDetailHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeDiagnosticJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeDiagnosticJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid diagnostic center ID"})
		return
	}

	var c DiagnosticCenter
	var districtValue, phone, email, description sql.NullString

	err = db.QueryRow(`
        SELECT id, name, address, district, phone, email, description
        FROM diagnostic_centers WHERE id = ?
    `, id).Scan(
		&c.ID, &c.Name, &c.Address,
		&districtValue, &phone, &email, &description,
	)

	if err == sql.ErrNoRows {
		writeDiagnosticJSON(w, http.StatusNotFound, map[string]string{"error": "Diagnostic center not found"})
		return
	}
	if err != nil {
		writeDiagnosticJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve diagnostic center"})
		return
	}

	if districtValue.Valid {
		c.District = &districtValue.String
	}
	if phone.Valid {
		c.Phone = &phone.String
	}
	if email.Valid {
		c.Email = &email.String
	}
	if description.Valid {
		c.Description = &description.String
	}

	rows, err := db.Query(`
        SELECT dt.id, dt.test_name, dt.description, ct.price
        FROM center_tests ct
        JOIN diagnostic_tests dt ON dt.id = ct.test_id
        WHERE ct.center_id = ?
        ORDER BY dt.test_name
    `, id)

	if err != nil {
		writeDiagnosticJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to retrieve test list"})
		return
	}
	defer rows.Close()

	tests := make([]DiagnosticTest, 0)

	for rows.Next() {
		var t DiagnosticTest
		var testDescription sql.NullString

		if err := rows.Scan(&t.ID, &t.TestName, &testDescription, &t.Price); err != nil {
			writeDiagnosticJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to read test data"})
			return
		}

		if testDescription.Valid {
			t.Description = &testDescription.String
		}
		tests = append(tests, t)
	}

	if err := rows.Err(); err != nil {
		writeDiagnosticJSON(w, http.StatusInternalServerError, map[string]string{"error": "Failed to read test data"})
		return
	}

	writeDiagnosticJSON(w, http.StatusOK, map[string]interface{}{
		"center": c,
		"tests":  tests,
	})
}
