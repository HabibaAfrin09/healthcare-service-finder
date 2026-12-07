package main

import (
	"net/http"
	"strconv"
	"strings"
)

type EmergencyService struct {
	ID          int64  `json:"id"`
	ServiceName string `json:"service_name"`
	ServiceType string `json:"service_type"`
	Address     string `json:"address"`
	Phone       string `json:"phone"`
	Description string `json:"description"`
}

type FavoriteMember struct {
	MemberID   int64  `json:"member_id"`
	FullName   string `json:"full_name"`
	MemberType string `json:"member_type"`
	Specialty  string `json:"specialty"`
	Workplace  string `json:"workplace_name"`
}

func emergencyServicesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
		return
	}

	q := strings.TrimSpace(r.URL.Query().Get("q"))
	serviceType := strings.TrimSpace(r.URL.Query().Get("service_type"))

	if len(q) > 200 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Search query too long"})
		return
	}

	if serviceType != "" && serviceType != "hospital" && serviceType != "ambulance" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid service type"})
		return
	}

	query := `
        SELECT id, service_name, service_type,
               COALESCE(address, ''), phone,
               COALESCE(description, '')
        FROM emergency_services
        WHERE (? = '' OR service_type = ?)
          AND (? = '' OR service_name LIKE ?
               OR COALESCE(address, '') LIKE ?
               OR phone LIKE ?)
        ORDER BY service_name
        LIMIT 100
    `

	search := "%" + q + "%"
	rows, err := db.QueryContext(r.Context(), query,
		serviceType, serviceType, q, search, search, search)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not retrieve emergency services"})
		return
	}
	defer rows.Close()

	services := []EmergencyService{}
	for rows.Next() {
		var item EmergencyService
		if err := rows.Scan(
			&item.ID, &item.ServiceName, &item.ServiceType,
			&item.Address, &item.Phone, &item.Description,
		); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not read emergency services"})
			return
		}
		services = append(services, item)
	}

	if err := rows.Err(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not read emergency services"})
		return
	}

	writeJSON(w, http.StatusOK, services)
}

func emergencyServiceDetailHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid service ID"})
		return
	}

	var item EmergencyService
	err = db.QueryRowContext(r.Context(), `
        SELECT id, service_name, service_type,
               COALESCE(address, ''), phone,
               COALESCE(description, '')
        FROM emergency_services WHERE id = ?
    `, id).Scan(
		&item.ID, &item.ServiceName, &item.ServiceType,
		&item.Address, &item.Phone, &item.Description,
	)

	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "Emergency service not found"})
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func favoritesHandler(w http.ResponseWriter, r *http.Request) {
	userID, err := getAuthenticatedUserID(r)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Invalid user identity"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		rows, err := db.QueryContext(r.Context(), `
            SELECT mp.id, u.full_name, mp.member_type,
                   COALESCE(mp.specialty, ''),
                   COALESCE(mp.workplace_name, '')
            FROM favorites f
            JOIN member_profiles mp ON mp.id = f.member_id
            JOIN users u ON u.id = mp.user_id
            WHERE f.user_id = ?
              AND mp.verification_status = 'approved'
            ORDER BY f.created_at DESC
        `, userID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not retrieve favorites"})
			return
		}
		defer rows.Close()

		items := []FavoriteMember{}
		for rows.Next() {
			var item FavoriteMember
			if err := rows.Scan(
				&item.MemberID, &item.FullName, &item.MemberType,
				&item.Specialty, &item.Workplace,
			); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not read favorites"})
				return
			}
			items = append(items, item)
		}

		if err := rows.Err(); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not read favorites"})
			return
		}
		writeJSON(w, http.StatusOK, items)

	case http.MethodPost:
		memberID, err := strconv.ParseInt(r.PathValue("memberID"), 10, 64)
		if err != nil || memberID <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid member ID"})
			return
		}

		var approved bool
		err = db.QueryRowContext(r.Context(), `
            SELECT EXISTS(
                SELECT 1 FROM member_profiles
                WHERE id = ? AND verification_status = 'approved'
            )
        `, memberID).Scan(&approved)

		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not verify member"})
			return
		}
		if !approved {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "Approved member not found"})
			return
		}

		_, err = db.ExecContext(r.Context(), `
            INSERT IGNORE INTO favorites (user_id, member_id)
            VALUES (?, ?)
        `, userID, memberID)

		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not add favorite"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "Favorite saved"})

	case http.MethodDelete:
		memberID, err := strconv.ParseInt(r.PathValue("memberID"), 10, 64)
		if err != nil || memberID <= 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid member ID"})
			return
		}

		_, err = db.ExecContext(r.Context(), `
            DELETE FROM favorites WHERE user_id = ? AND member_id = ?
        `, userID, memberID)

		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not remove favorite"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"message": "Favorite removed"})

	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
	}
}
