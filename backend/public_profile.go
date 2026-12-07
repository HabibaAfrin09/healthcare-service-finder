package main

import (
	"database/sql"
	"errors"
	"net/http"
	"strconv"
)

func publicMemberProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Method not allowed",
		})
		return
	}

	profileID, err := strconv.ParseInt(r.PathValue("profileID"), 10, 64)
	if err != nil || profileID <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid member profile ID",
		})
		return
	}

	var (
		fullName        string
		memberType      string
		degree          sql.NullString
		qualifications  sql.NullString
		specialty       sql.NullString
		experience      int
		workplaceName   sql.NullString
		district        sql.NullString
		workplaceType   sql.NullString
		consultationFee sql.NullFloat64
		assistantPhone  sql.NullString
		availableTimes  sql.NullString
		averageRating   float64
		reviewCount     int
	)

	err = db.QueryRowContext(
		r.Context(),
		`SELECT
			u.full_name,
			mp.member_type,
			mp.degree,
			mp.qualifications,
			mp.specialty,
			mp.experience_years,
			mp.workplace_name,
			mp.district,
			mp.workplace_type,
			mp.consultation_fee,
			mp.assistant_phone,
			mp.available_times,
			COALESCE(
				(SELECT AVG(rv.rating)
				 FROM reviews rv
				 WHERE rv.member_id = mp.id), 0
			),
			(SELECT COUNT(*)
			 FROM reviews rv
			 WHERE rv.member_id = mp.id)
		FROM member_profiles mp
		JOIN users u ON u.id = mp.user_id
		WHERE mp.id = ?
		  AND mp.verification_status = 'approved'`,
		profileID,
	).Scan(
		&fullName,
		&memberType,
		&degree,
		&qualifications,
		&specialty,
		&experience,
		&workplaceName,
		&district,
		&workplaceType,
		&consultationFee,
		&assistantPhone,
		&availableTimes,
		&averageRating,
		&reviewCount,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "Approved member profile not found",
		})
		return
	}

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not load public profile",
		})
		return
	}

	var fee interface{}
	if consultationFee.Valid {
		fee = consultationFee.Float64
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"profile_id":       profileID,
		"full_name":        fullName,
		"member_type":      memberType,
		"degree":           degree.String,
		"qualifications":   qualifications.String,
		"specialty":        specialty.String,
		"experience_years": experience,
		"workplace_name":   workplaceName.String,
		"district":         district.String,
		"workplace_type":   workplaceType.String,
		"consultation_fee": fee,
		"assistant_phone":  assistantPhone.String,
		"available_times":  availableTimes.String,
		"average_rating":   averageRating,
		"review_count":     reviewCount,
	})
}
