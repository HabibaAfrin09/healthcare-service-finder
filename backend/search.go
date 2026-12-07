package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

type SearchMember struct {
	ID              int64    `json:"id"`
	FullName        string   `json:"full_name"`
	MemberType      string   `json:"member_type"`
	Degree          *string  `json:"degree"`
	Specialty       *string  `json:"specialty"`
	ExperienceYears int      `json:"experience_years"`
	WorkplaceName   *string  `json:"workplace_name"`
	District        *string  `json:"district"`
	ConsultationFee *float64 `json:"consultation_fee"`
}

func searchMembersHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	if r.Method != http.MethodGet {
		http.Error(w, `{"error":"Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	query := strings.TrimSpace(r.URL.Query().Get("q"))
	memberType := strings.TrimSpace(r.URL.Query().Get("member_type"))
	specialty := strings.TrimSpace(r.URL.Query().Get("specialty"))
	district := strings.TrimSpace(r.URL.Query().Get("district"))

	if len(query) > 150 || len(specialty) > 150 || len(district) > 100 {
		http.Error(w, `{"error":"Search input too long"}`, http.StatusBadRequest)
		return
	}

	if memberType != "" &&
		memberType != "doctor" &&
		memberType != "nurse" &&
		memberType != "midwife" {
		http.Error(w, `{"error":"Invalid member type"}`, http.StatusBadRequest)
		return
	}

	sqlQuery := `
        SELECT
            mp.id,
            u.full_name,
            mp.member_type,
            mp.degree,
            mp.specialty,
            mp.experience_years,
            mp.workplace_name,
            mp.district,
            mp.consultation_fee
        FROM member_profiles mp
        JOIN users u ON mp.user_id = u.id
        WHERE mp.verification_status = 'approved'
    `

	args := []interface{}{}

	if query != "" {
		sqlQuery += `
            AND (
                u.full_name LIKE ?
                OR mp.specialty LIKE ?
                OR mp.workplace_name LIKE ?
                OR mp.district LIKE ?
            )
        `
		pattern := "%" + query + "%"
		args = append(args, pattern, pattern, pattern, pattern)
	}

	if memberType != "" {
		sqlQuery += " AND mp.member_type = ?"
		args = append(args, memberType)
	}

	if specialty != "" {
		sqlQuery += " AND mp.specialty LIKE ?"
		args = append(args, "%"+specialty+"%")
	}

	if district != "" {
		sqlQuery += " AND mp.district LIKE ?"
		args = append(args, "%"+district+"%")
	}

	sqlQuery += " ORDER BY u.full_name ASC LIMIT 100"

	rows, err := db.QueryContext(r.Context(), sqlQuery, args...)
	if err != nil {
		http.Error(w, `{"error":"Search failed"}`, http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	members := []SearchMember{}

	for rows.Next() {
		var member SearchMember

		err := rows.Scan(
			&member.ID,
			&member.FullName,
			&member.MemberType,
			&member.Degree,
			&member.Specialty,
			&member.ExperienceYears,
			&member.WorkplaceName,
			&member.District,
			&member.ConsultationFee,
		)

		if err != nil {
			http.Error(w, `{"error":"Could not read search results"}`, http.StatusInternalServerError)
			return
		}

		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, `{"error":"Could not complete search"}`, http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(members)
}
