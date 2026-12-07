package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type adminDiagnosticCenterInput struct {
	Name        string `json:"name"`
	Address     string `json:"address"`
	District    string `json:"district"`
	Phone       string `json:"phone"`
	Email       string `json:"email"`
	Description string `json:"description"`
}

func readDiagnosticCenterInput(w http.ResponseWriter, r *http.Request) (adminDiagnosticCenterInput, bool) {
	var input adminDiagnosticCenterInput

	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
		return input, false
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Address = strings.TrimSpace(input.Address)
	input.District = strings.TrimSpace(input.District)
	input.Phone = strings.TrimSpace(input.Phone)
	input.Email = strings.TrimSpace(input.Email)
	input.Description = strings.TrimSpace(input.Description)

	if input.Name == "" || input.Address == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Center name and address are required"})
		return input, false
	}

	if len(input.Name) > 200 || len(input.District) > 100 ||
		len(input.Phone) > 20 || len(input.Email) > 150 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "One or more fields exceed the allowed length"})
		return input, false
	}

	return input, true
}

func diagnosticCenterIDFromRequest(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid diagnostic center ID"})
		return 0, false
	}
	return id, true
}

func adminCreateDiagnosticCenterHandler(w http.ResponseWriter, r *http.Request) {
	input, ok := readDiagnosticCenterInput(w, r)
	if !ok {
		return
	}

	result, err := db.ExecContext(r.Context(), `
        INSERT INTO diagnostic_centers
            (name, address, district, phone, email, description)
        VALUES (?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''))
    `, input.Name, input.Address, input.District, input.Phone, input.Email, input.Description)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not create diagnostic center"})
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Center was created but its ID could not be read"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]interface{}{
		"message": "Diagnostic center created successfully",
		"id":      id,
	})
}

func adminUpdateDiagnosticCenterHandler(w http.ResponseWriter, r *http.Request) {
	id, ok := diagnosticCenterIDFromRequest(w, r)
	if !ok {
		return
	}

	input, ok := readDiagnosticCenterInput(w, r)
	if !ok {
		return
	}

	result, err := db.ExecContext(r.Context(), `
        UPDATE diagnostic_centers
        SET name = ?, address = ?, district = NULLIF(?, ''),
            phone = NULLIF(?, ''), email = NULLIF(?, ''),
            description = NULLIF(?, '')
        WHERE id = ?
    `, input.Name, input.Address, input.District, input.Phone,
		input.Email, input.Description, id)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not update diagnostic center"})
		return
	}

	affected, err := result.RowsAffected()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not verify center update"})
		return
	}

	if affected == 0 {
		var exists int
		err := db.QueryRowContext(r.Context(),
			"SELECT 1 FROM diagnostic_centers WHERE id = ?", id).Scan(&exists)
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Diagnostic center not found"})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not verify diagnostic center"})
			return
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Diagnostic center updated successfully",
	})
}

type adminDiagnosticTestInput struct {
	TestName    string  `json:"test_name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
}

func adminAddDiagnosticTestPriceHandler(w http.ResponseWriter, r *http.Request) {
	centerID, ok := diagnosticCenterIDFromRequest(w, r)
	if !ok {
		return
	}

	var input adminDiagnosticTestInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&input); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
		return
	}

	input.TestName = strings.TrimSpace(input.TestName)
	input.Description = strings.TrimSpace(input.Description)

	if input.TestName == "" || len(input.TestName) > 200 || input.Price < 0 || input.Price > 99999999.99 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "A valid test name and non-negative price are required"})
		return
	}

	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not start test update"})
		return
	}
	defer tx.Rollback()

	var exists int
	err = tx.QueryRowContext(r.Context(),
		"SELECT 1 FROM diagnostic_centers WHERE id = ?", centerID).Scan(&exists)
	if err == sql.ErrNoRows {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Diagnostic center not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not find diagnostic center"})
		return
	}

	var testID int64
	err = tx.QueryRowContext(r.Context(),
		"SELECT id FROM diagnostic_tests WHERE test_name = ?", input.TestName).Scan(&testID)

	if err == sql.ErrNoRows {
		result, insertErr := tx.ExecContext(r.Context(), `
            INSERT INTO diagnostic_tests (test_name, description)
            VALUES (?, NULLIF(?, ''))
        `, input.TestName, input.Description)
		if insertErr != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not create diagnostic test"})
			return
		}
		testID, err = result.LastInsertId()
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not read diagnostic test ID"})
			return
		}
	} else if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not find diagnostic test"})
		return
	} else if input.Description != "" {
		_, err = tx.ExecContext(r.Context(),
			"UPDATE diagnostic_tests SET description = ? WHERE id = ?", input.Description, testID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not update test description"})
			return
		}
	}

	var centerTestID int64
	err = tx.QueryRowContext(r.Context(), `
        SELECT id FROM center_tests WHERE center_id = ? AND test_id = ?
    `, centerID, testID).Scan(&centerTestID)

	if err == sql.ErrNoRows {
		_, err = tx.ExecContext(r.Context(), `
            INSERT INTO center_tests (center_id, test_id, price)
            VALUES (?, ?, ?)
        `, centerID, testID, input.Price)
	} else if err == nil {
		_, err = tx.ExecContext(r.Context(), `
            UPDATE center_tests SET price = ? WHERE id = ?
        `, input.Price, centerTestID)
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not save test price"})
		return
	}

	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not complete test price update"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Test and price saved successfully",
	})
}
