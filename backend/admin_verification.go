package main

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type PendingVerification struct {
	ProfileID          int64  `json:"profile_id"`
	UserID             int64  `json:"user_id"`
	FullName           string `json:"full_name"`
	Email              string `json:"email"`
	Phone              string `json:"phone"`
	MemberType         string `json:"member_type"`
	Degree             string `json:"degree"`
	Qualifications     string `json:"qualifications"`
	Specialty          string `json:"specialty"`
	ExperienceYears    int    `json:"experience_years"`
	WorkplaceName      string `json:"workplace_name"`
	WorkplaceType      string `json:"workplace_type"`
	ConsultationFee    string `json:"consultation_fee"`
	AssistantPhone     string `json:"assistant_phone"`
	AvailableTimes     string `json:"available_times"`
	VerificationStatus string `json:"verification_status"`
	DocumentCount      int    `json:"document_count"`
}

func adminVerificationsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Method not allowed",
		})
		return
	}

	rows, err := db.QueryContext(r.Context(), `
		SELECT
			mp.id,
			u.id,
			u.full_name,
			u.email,
			COALESCE(u.phone, ''),
			mp.member_type,
			COALESCE(mp.degree, ''),
			COALESCE(mp.qualifications, ''),
			COALESCE(mp.specialty, ''),
			mp.experience_years,
			COALESCE(mp.workplace_name, ''),
			COALESCE(mp.workplace_type, ''),
			COALESCE(CAST(mp.consultation_fee AS CHAR), ''),
			COALESCE(mp.assistant_phone, ''),
			COALESCE(mp.available_times, ''),
			mp.verification_status,
			COUNT(md.id)
		FROM member_profiles mp
		JOIN users u ON u.id = mp.user_id
		LEFT JOIN member_documents md ON md.member_id = mp.id
		WHERE mp.verification_status = 'pending'
		GROUP BY mp.id, u.id
		ORDER BY mp.created_at ASC
	`)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not retrieve pending verifications",
		})
		return
	}
	defer rows.Close()

	verifications := []PendingVerification{}

	for rows.Next() {
		var item PendingVerification

		err := rows.Scan(
			&item.ProfileID,
			&item.UserID,
			&item.FullName,
			&item.Email,
			&item.Phone,
			&item.MemberType,
			&item.Degree,
			&item.Qualifications,
			&item.Specialty,
			&item.ExperienceYears,
			&item.WorkplaceName,
			&item.WorkplaceType,
			&item.ConsultationFee,
			&item.AssistantPhone,
			&item.AvailableTimes,
			&item.VerificationStatus,
			&item.DocumentCount,
		)

		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Could not read verification data",
			})
			return
		}

		verifications = append(verifications, item)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not process verification data",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"count":         len(verifications),
		"verifications": verifications,
	})
}

type VerificationDecision struct {
	Status string `json:"status"`
}

func adminVerificationDecisionHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	profileID, err := strconv.ParseInt(r.PathValue("profileID"), 10, 64)
	if err != nil || profileID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid member profile ID"})
		return
	}

	var decision VerificationDecision
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&decision); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid JSON body"})
		return
	}

	decision.Status = strings.ToLower(strings.TrimSpace(decision.Status))
	if decision.Status != "approved" && decision.Status != "rejected" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Status must be approved or rejected"})
		return
	}

	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not start verification update"})
		return
	}
	defer tx.Rollback()

	var userID int64
	err = tx.QueryRowContext(
		r.Context(),
		`SELECT user_id FROM member_profiles
         WHERE id = ? AND verification_status = 'pending'
         FOR UPDATE`,
		profileID,
	).Scan(&userID)

	if err != nil {
		if err == sql.ErrNoRows {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "Profile not found or no longer pending"})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not find pending profile"})
		return
	}

	_, err = tx.ExecContext(
		r.Context(),
		`UPDATE member_profiles SET verification_status = ? WHERE id = ?`,
		decision.Status,
		profileID,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not update verification status"})
		return
	}

	newRole := "user"
	if decision.Status == "approved" {
		newRole = "member"
	}

	_, err = tx.ExecContext(
		r.Context(),
		`UPDATE users SET role = ? WHERE id = ?`,
		newRole,
		userID,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not update account role"})
		return
	}

	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not complete verification"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Verification status and account role updated successfully",
		"status":  decision.Status,
		"role":    newRole,
	})
}

// Prevent accidental unused-import errors if the SQL package is removed later.
var _ = sql.ErrNoRows
