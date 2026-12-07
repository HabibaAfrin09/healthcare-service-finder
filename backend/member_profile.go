package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

func nullableString(value string) interface{} {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return value
}

type MemberProfileRequest struct {
	MemberType      string   `json:"member_type"`
	Degree          string   `json:"degree"`
	Qualifications  string   `json:"qualifications"`
	Specialty       string   `json:"specialty"`
	ExperienceYears int      `json:"experience_years"`
	WorkplaceName   string   `json:"workplace_name"`
	District        string   `json:"district"`
	WorkplaceType   string   `json:"workplace_type"`
	ConsultationFee *float64 `json:"consultation_fee"`
	AssistantPhone  string   `json:"assistant_phone"`
	AvailableTimes  string   `json:"available_times"`
}

func validateMemberProfile(p *MemberProfileRequest) error {
	p.MemberType = strings.TrimSpace(p.MemberType)
	p.Degree = strings.TrimSpace(p.Degree)
	p.Qualifications = strings.TrimSpace(p.Qualifications)
	p.Specialty = strings.TrimSpace(p.Specialty)
	p.WorkplaceName = strings.TrimSpace(p.WorkplaceName)
	p.District = strings.TrimSpace(p.District)
	p.WorkplaceType = strings.TrimSpace(p.WorkplaceType)
	p.AssistantPhone = strings.TrimSpace(p.AssistantPhone)
	p.AvailableTimes = strings.TrimSpace(p.AvailableTimes)

	if p.MemberType != "doctor" &&
		p.MemberType != "nurse" &&
		p.MemberType != "midwife" {
		return errors.New("invalid member type")
	}

	if len(p.Degree) > 255 {
		return errors.New("degree is too long")
	}

	if len(p.Specialty) > 150 {
		return errors.New("specialty is too long")
	}

	if p.ExperienceYears < 0 || p.ExperienceYears > 80 {
		return errors.New("experience must be between 0 and 80")
	}

	if len(p.WorkplaceName) > 200 {
		return errors.New("workplace name is too long")
	}

	if len(p.District) > 100 {
		return errors.New("district is too long")
	}

	if p.WorkplaceType != "" &&
		p.WorkplaceType != "government" &&
		p.WorkplaceType != "private" {
		return errors.New("invalid workplace type")
	}

	if p.ConsultationFee != nil {
		fee := *p.ConsultationFee

		if math.IsNaN(fee) || math.IsInf(fee, 0) ||
			fee < 0 || fee > 99999999.99 {
			return errors.New("invalid consultation fee")
		}
	}

	if p.AssistantPhone != "" {
		validPhone := regexp.MustCompile(`^01[0-9]{9}$`)

		if !validPhone.MatchString(p.AssistantPhone) {
			return errors.New("invalid assistant phone number")
		}
	}

	if len(p.AssistantPhone) > 20 {
		return errors.New("assistant phone is too long")
	}

	return nil
}

// This function must only be called after JWT authentication.
// userID must come from the verified token, never the request body.
func saveMemberProfile(
	ctx context.Context,
	userID int64,
	p MemberProfileRequest,
) error {
	if userID <= 0 {
		return errors.New("invalid user ID")
	}

	if err := validateMemberProfile(&p); err != nil {
		return err
	}

	// A transaction ensures the user is checked and the profile
	// is inserted consistently.
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var role string

	err = tx.QueryRowContext(
		ctx,
		"SELECT role FROM users WHERE id = ? FOR UPDATE",
		userID,
	).Scan(&role)

	if err != nil {
		return err
	}

	if role != "user" && role != "member" {
		return errors.New("only user accounts can create member profiles")
	}

	var workplaceType interface{}
	if p.WorkplaceType != "" {
		workplaceType = p.WorkplaceType
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO member_profiles
		(user_id, member_type, degree, qualifications,
		specialty, experience_years, workplace_name, district,
		workplace_type, consultation_fee, assistant_phone,
		available_times)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID,
		p.MemberType,
		p.Degree,
		p.Qualifications,
		p.Specialty,
		p.ExperienceYears,
		p.WorkplaceName,
		nullableString(p.District),
		workplaceType,
		p.ConsultationFee,
		p.AssistantPhone,
		p.AvailableTimes,
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}

// POST /api/member/profile
func createMemberProfileHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "Method not allowed",
		})
		return
	}

	claims, ok := r.Context().Value(userClaimsKey).(*Claims)
	if !ok || claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Authentication required",
		})
		return
	}

	if !strings.HasPrefix(claims.Subject, "user:") {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Invalid user identity",
		})
		return
	}

	userID, err := strconv.ParseInt(strings.TrimPrefix(claims.Subject, "user:"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Invalid user identity",
		})
		return
	}

	var profile MemberProfileRequest

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&profile); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid JSON request",
		})
		return
	}

	if err := validateMemberProfile(&profile); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	if err := saveMemberProfile(r.Context(), userID, profile); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate entry") {
			writeJSON(w, http.StatusConflict, map[string]string{
				"error": "Member profile already exists",
			})
			return
		}

		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not save member profile",
		})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"message": "Member profile created successfully. Waiting for admin verification.",
	})
}

// GET /api/member/profile
func getMyMemberProfileHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := getAuthenticatedUserID(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}

	var fullName string
	var memberType string
	var degree, qualifications, specialty sql.NullString
	var workplaceName, workplaceType sql.NullString
	var district sql.NullString
	var assistantPhone, availableTimes sql.NullString
	var consultationFee sql.NullFloat64
	var experience int
	var verificationStatus string

	err = db.QueryRowContext(
		r.Context(),
		`SELECT u.full_name, mp.member_type, mp.degree, mp.qualifications,
		mp.specialty, mp.experience_years, mp.workplace_name, mp.district,
		mp.workplace_type, mp.consultation_fee, mp.assistant_phone,
		mp.available_times, mp.verification_status
		FROM member_profiles mp
		JOIN users u ON u.id = mp.user_id
		WHERE mp.user_id = ?`,
		userID,
	).Scan(
		&fullName, &memberType, &degree, &qualifications,
		&specialty, &experience, &workplaceName, &district,
		&workplaceType, &consultationFee, &assistantPhone,
		&availableTimes, &verificationStatus,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "Member profile not found",
		})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not load member profile",
		})
		return
	}

	var fee interface{}
	if consultationFee.Valid {
		fee = consultationFee.Float64
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"full_name":           fullName,
		"member_type":         memberType,
		"degree":              degree.String,
		"qualifications":      qualifications.String,
		"specialty":           specialty.String,
		"experience_years":    experience,
		"workplace_name":      workplaceName.String,
		"district":            district.String,
		"workplace_type":      workplaceType.String,
		"consultation_fee":    fee,
		"assistant_phone":     assistantPhone.String,
		"available_times":     availableTimes.String,
		"verification_status": verificationStatus,
	})
}

// PUT /api/member/profile
func updateMyMemberProfileHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := getAuthenticatedUserID(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}

	var p MemberProfileRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "Invalid profile data",
		})
		return
	}
	if err := validateMemberProfile(&p); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	tx, err := db.BeginTx(r.Context(), nil)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not start profile update",
		})
		return
	}
	defer tx.Rollback()

	var role string
	err = tx.QueryRowContext(
		r.Context(),
		"SELECT role FROM users WHERE id = ? FOR UPDATE",
		userID,
	).Scan(&role)

	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "User not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not verify account",
		})
		return
	}
	if role != "user" && role != "member" {
		writeJSON(w, http.StatusForbidden, map[string]string{
			"error": "This account cannot edit a member profile",
		})
		return
	}

	result, err := tx.ExecContext(
		r.Context(),
		`UPDATE member_profiles SET
		member_type = ?, degree = ?, qualifications = ?, specialty = ?,
		experience_years = ?, workplace_name = ?, district = ?, workplace_type = ?,
		consultation_fee = ?, assistant_phone = ?, available_times = ?,
		verification_status = 'pending'
		WHERE user_id = ?`,
		p.MemberType,
		nullableString(p.Degree),
		nullableString(p.Qualifications),
		nullableString(p.Specialty),
		p.ExperienceYears,
		nullableString(p.WorkplaceName),
		nullableString(p.District),
		nullableString(p.WorkplaceType),
		p.ConsultationFee,
		nullableString(p.AssistantPhone),
		nullableString(p.AvailableTimes),
		userID,
	)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not update member profile",
		})
		return
	}

	rows, err := result.RowsAffected()
	if err != nil || rows == 0 {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "Member profile not found. Create your profile first.",
		})
		return
	}

	// Editing an approved profile requires a fresh admin review.
	if role == "member" {
		_, err = tx.ExecContext(
			r.Context(),
			"UPDATE users SET role = 'user' WHERE id = ?",
			userID,
		)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "Could not reset account verification",
			})
			return
		}
	}

	if err := tx.Commit(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{
			"error": "Could not complete profile update",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Profile updated. Admin verification is pending again.",
	})
}
