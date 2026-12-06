package main

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

type MemberProfileRequest struct {
	MemberType      string   `json:"member_type"`
	Degree          string   `json:"degree"`
	Qualifications  string   `json:"qualifications"`
	Specialty       string   `json:"specialty"`
	ExperienceYears int      `json:"experience_years"`
	WorkplaceName   string   `json:"workplace_name"`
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
		specialty, experience_years, workplace_name,
		workplace_type, consultation_fee, assistant_phone,
		available_times)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID,
		p.MemberType,
		p.Degree,
		p.Qualifications,
		p.Specialty,
		p.ExperienceYears,
		p.WorkplaceName,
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
