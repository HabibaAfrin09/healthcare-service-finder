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

	mysqlDriver "github.com/go-sql-driver/mysql"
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

func nullableString(value string) interface{} {
	if value == "" {
		return nil
	}
	return value
}

func getAuthenticatedUserID(r *http.Request) (int64, error) {
	claims, ok := r.Context().Value(userClaimsKey).(*Claims)

	if !ok || claims == nil {
		return 0, errors.New("authentication required")
	}

	userID, err := strconv.ParseInt(
		strings.TrimPrefix(claims.Subject, "user:"),
		10,
		64,
	)

	if err != nil || userID <= 0 {
		return 0, errors.New("invalid user identity")
	}

	return userID, nil
}
func checkMemberRole(ctx context.Context, userID int64) error {
	var role string
	err := db.QueryRowContext(
		ctx,
		"SELECT role FROM users WHERE id = ?",
		userID,
	).Scan(&role)

	if err != nil {
		return err
	}
	if role != "member" {
		return errors.New("only healthcare members can access member profiles")
	}
	return nil
}

func saveMemberProfile(ctx context.Context, userID int64, p MemberProfileRequest) error {
	if userID <= 0 {
		return errors.New("invalid user ID")
	}
	if err := validateMemberProfile(&p); err != nil {
		return err
	}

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
	if role != "member" {
		return errors.New("only members can create profiles")
	}

	_, err = tx.ExecContext(
		ctx,
		`INSERT INTO member_profiles
		(user_id, member_type, degree, qualifications, specialty,
		experience_years, workplace_name, workplace_type,
		consultation_fee, assistant_phone, available_times)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		userID,
		p.MemberType,
		nullableString(p.Degree),
		nullableString(p.Qualifications),
		nullableString(p.Specialty),
		p.ExperienceYears,
		nullableString(p.WorkplaceName),
		nullableString(p.WorkplaceType),
		p.ConsultationFee,
		nullableString(p.AssistantPhone),
		nullableString(p.AvailableTimes),
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func updateMemberProfile(ctx context.Context, userID int64, p MemberProfileRequest) error {
	if userID <= 0 {
		return errors.New("invalid user ID")
	}
	if err := validateMemberProfile(&p); err != nil {
		return err
	}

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
	if role != "member" {
		return errors.New("only members can update profiles")
	}

	var profileID int64
	err = tx.QueryRowContext(
		ctx,
		"SELECT id FROM member_profiles WHERE user_id = ?",
		userID,
	).Scan(&profileID)
	if err != nil {
		return err
	}

	_, err = tx.ExecContext(
		ctx,
		`UPDATE member_profiles SET
		member_type = ?, degree = ?, qualifications = ?, specialty = ?,
		experience_years = ?, workplace_name = ?, workplace_type = ?,
		consultation_fee = ?, assistant_phone = ?, available_times = ?,
		verification_status = 'pending'
		WHERE user_id = ?`,
		p.MemberType,
		nullableString(p.Degree),
		nullableString(p.Qualifications),
		nullableString(p.Specialty),
		p.ExperienceYears,
		nullableString(p.WorkplaceName),
		nullableString(p.WorkplaceType),
		p.ConsultationFee,
		nullableString(p.AssistantPhone),
		nullableString(p.AvailableTimes),
		userID,
	)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func memberProfileHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := getAuthenticatedUserID(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": err.Error()})
		return
	}

	if err := checkMemberRole(r.Context(), userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "User not found"})
		} else if err.Error() == "only healthcare members can access member profiles" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": err.Error()})
		} else {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not verify member account"})
		}
		return
	}

	switch r.Method {
	case http.MethodGet:
		getMemberProfileHandler(w, r, userID)
	case http.MethodPost:
		createMemberProfileHandler(w, r, userID)
	case http.MethodPut:
		updateMemberProfileHandler(w, r, userID)
	default:
		w.Header().Set("Allow", "GET, POST, PUT")
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
	}
}

func decodeMemberProfile(w http.ResponseWriter, r *http.Request) (MemberProfileRequest, error) {
	var p MemberProfileRequest
	err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1048576)).Decode(&p)
	if err != nil {
		return p, err
	}
	return p, validateMemberProfile(&p)
}

func createMemberProfileHandler(w http.ResponseWriter, r *http.Request, userID int64) {
	p, err := decodeMemberProfile(w, r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	err = saveMemberProfile(r.Context(), userID, p)
	if err != nil {
		var mysqlErr *mysqlDriver.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			writeJSON(w, http.StatusConflict, map[string]string{"error": "Member profile already exists. Use PUT to update it."})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not save member profile"})
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{"message": "Member profile created successfully"})
}

func updateMemberProfileHandler(w http.ResponseWriter, r *http.Request, userID int64) {
	p, err := decodeMemberProfile(w, r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}

	err = updateMemberProfile(r.Context(), userID, p)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Member profile not found. Create your profile first."})
			return
		}
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not update member profile"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "Member profile updated successfully. Verification is pending again."})
}

func getMemberProfileHandler(w http.ResponseWriter, r *http.Request, userID int64) {
	var fullName string
	var memberType, degree, qualifications, specialty sql.NullString
	var experience int
	var workplaceName, workplaceType, assistantPhone, availableTimes sql.NullString
	var consultationFee sql.NullFloat64
	var verificationStatus string

	err := db.QueryRowContext(
		r.Context(),
		`SELECT u.full_name, mp.member_type, mp.degree, mp.qualifications,
		mp.specialty, mp.experience_years, mp.workplace_name,
		mp.workplace_type, mp.consultation_fee, mp.assistant_phone,
		mp.available_times, mp.verification_status
		FROM member_profiles mp
		JOIN users u ON u.id = mp.user_id
		WHERE mp.user_id = ?`,
		userID,
	).Scan(
		&fullName, &memberType, &degree, &qualifications,
		&specialty, &experience, &workplaceName,
		&workplaceType, &consultationFee, &assistantPhone,
		&availableTimes, &verificationStatus,
	)

	if errors.Is(err, sql.ErrNoRows) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Member profile not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not load member profile"})
		return
	}

	var fee interface{}
	if consultationFee.Valid {
		fee = consultationFee.Float64
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"full_name":           fullName,
		"member_type":         memberType.String,
		"degree":              degree.String,
		"qualifications":      qualifications.String,
		"specialty":           specialty.String,
		"experience_years":    experience,
		"workplace_name":      workplaceName.String,
		"workplace_type":      workplaceType.String,
		"consultation_fee":    fee,
		"assistant_phone":     assistantPhone.String,
		"available_times":     availableTimes.String,
		"verification_status": verificationStatus,
	})
}
