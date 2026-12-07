package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type contextKey string

const userClaimsKey contextKey = "userClaims"

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		parts := strings.SplitN(authHeader, " ", 2)

		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Authorization token required",
			})
			return
		}

		claims, err := validateJWT(parts[1])

		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "Invalid or expired token",
			})
			return
		}

		ctx := context.WithValue(r.Context(), userClaimsKey, claims)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func requireRole(allowedRoles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := r.Context().Value(userClaimsKey).(*Claims)

			if !ok || claims == nil {
				writeJSON(w, http.StatusUnauthorized, map[string]string{
					"error": "Authentication required",
				})
				return
			}

			for _, role := range allowedRoles {
				if claims.Role == role {
					next.ServeHTTP(w, r)
					return
				}
			}

			writeJSON(w, http.StatusForbidden, map[string]string{
				"error": "You are not authorized to access this resource",
			})
		})
	}
}

func meHandler(w http.ResponseWriter, r *http.Request) {
	claims, ok := r.Context().Value(userClaimsKey).(*Claims)

	if !ok || claims == nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Authentication required",
		})
		return
	}

	userID := strings.TrimPrefix(claims.Subject, "user:")

	id, err := strconv.ParseInt(userID, 10, 64)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{
			"error": "Invalid user identity",
		})
		return
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"message": "Authenticated successfully",
		"user_id": id,
		"role":    claims.Role,
	})
}

func adminTestHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"message": "Admin access granted",
	})
}

func getAuthenticatedUserID(r *http.Request) (int64, error) {
	claims, ok := r.Context().Value(userClaimsKey).(*Claims)
	if !ok || claims == nil || !strings.HasPrefix(claims.Subject, "user:") {
		return 0, errors.New("authenticated user not found")
	}

	userID, err := strconv.ParseInt(strings.TrimPrefix(claims.Subject, "user:"), 10, 64)
	if err != nil || userID <= 0 {
		return 0, errors.New("invalid user identity")
	}

	return userID, nil
}
