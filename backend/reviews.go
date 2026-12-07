package main

import (
"database/sql"
"encoding/json"
"errors"
"net/http"
"strconv"
"strings"
"time"
"unicode/utf8"

"github.com/go-sql-driver/mysql"
)

func reviewJSON(w http.ResponseWriter, status int, data interface{}) {
w.Header().Set("Content-Type", "application/json")
w.WriteHeader(status)
_ = json.NewEncoder(w).Encode(data)
}

const maxReviewCommentLength = 2000

type ReviewRequest struct {
Rating  int    `json:"rating"`
Comment string `json:"comment"`
}

type ReviewResponse struct {
ID           int64     `json:"id"`
MemberID     int64     `json:"member_id"`
ReviewerName string    `json:"reviewer_name"`
Rating       int       `json:"rating"`
Comment      string    `json:"comment"`
CreatedAt    time.Time `json:"created_at"`
}

func validateReviewRequest(req *ReviewRequest) error {
req.Comment = strings.TrimSpace(req.Comment)

if req.Rating < 1 || req.Rating > 5 {
return errors.New("rating must be between 1 and 5")
}

if !utf8.ValidString(req.Comment) {
return errors.New("comment contains invalid text")
}

if utf8.RuneCountInString(req.Comment) > maxReviewCommentLength {
return errors.New("comment must not exceed 2000 characters")
}

return nil
}

func parseReviewProfileID(r *http.Request) (int64, error) {
id, err := strconv.ParseInt(r.PathValue("profileID"), 10, 64)
if err != nil || id <= 0 {
return 0, errors.New("invalid member profile ID")
}
return id, nil
}

func getApprovedReviewProfileOwner(w http.ResponseWriter, r *http.Request, profileID int64) (int64, bool) {
var ownerID int64

err := db.QueryRowContext(
r.Context(),
`SELECT user_id FROM member_profiles
 WHERE id = ? AND verification_status = 'approved'`,
profileID,
).Scan(&ownerID)

if errors.Is(err, sql.ErrNoRows) {
reviewJSON(w, http.StatusNotFound, map[string]string{"error": "Approved member profile not found"})
return 0, false
}

if err != nil {
reviewJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not verify member profile"})
return 0, false
}

return ownerID, true
}

func listMemberReviewsHandler(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodGet {
reviewJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
return
}

profileID, err := parseReviewProfileID(r)
if err != nil {
reviewJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
return
}

if _, ok := getApprovedReviewProfileOwner(w, r, profileID); !ok {
return
}

rows, err := db.QueryContext(
r.Context(),
`SELECT rv.id, rv.member_id, u.full_name,
        rv.rating, COALESCE(rv.comment, ''), rv.created_at
 FROM reviews rv
 JOIN users u ON u.id = rv.user_id
 WHERE rv.member_id = ?
 ORDER BY rv.created_at DESC LIMIT 100`,
profileID,
)
if err != nil {
reviewJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not load reviews"})
return
}
defer rows.Close()

reviews := make([]ReviewResponse, 0)

for rows.Next() {
var review ReviewResponse
if err := rows.Scan(
&review.ID, &review.MemberID, &review.ReviewerName,
&review.Rating, &review.Comment, &review.CreatedAt,
); err != nil {
reviewJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not read reviews"})
return
}
reviews = append(reviews, review)
}

if err := rows.Err(); err != nil {
reviewJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not read reviews"})
return
}

reviewJSON(w, http.StatusOK, map[string]interface{}{"reviews": reviews})
}

func createMemberReviewHandler(w http.ResponseWriter, r *http.Request) {
if r.Method != http.MethodPost {
reviewJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "Method not allowed"})
return
}

profileID, err := parseReviewProfileID(r)
if err != nil {
reviewJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
return
}

claims, ok := r.Context().Value(userClaimsKey).(*Claims)
if !ok || claims == nil {
reviewJSON(w, http.StatusUnauthorized, map[string]string{"error": "Authentication required"})
return
}

userID, err := strconv.ParseInt(strings.TrimPrefix(claims.Subject, "user:"), 10, 64)
if err != nil || userID <= 0 {
reviewJSON(w, http.StatusUnauthorized, map[string]string{"error": "Invalid user identity"})
return
}

if claims.Role != "user" {
reviewJSON(w, http.StatusForbidden, map[string]string{"error": "Only regular users can submit reviews"})
return
}

ownerID, ok := getApprovedReviewProfileOwner(w, r, profileID)
if !ok {
return
}

if ownerID == userID {
reviewJSON(w, http.StatusForbidden, map[string]string{"error": "You cannot review your own profile"})
return
}

var req ReviewRequest
decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1048576))
decoder.DisallowUnknownFields()

if err := decoder.Decode(&req); err != nil {
reviewJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid review request"})
return
}

if err := validateReviewRequest(&req); err != nil {
reviewJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
return
}

result, err := db.ExecContext(
r.Context(),
`INSERT INTO reviews (user_id, member_id, rating, comment)
 VALUES (?, ?, ?, ?)`,
userID, profileID, req.Rating, req.Comment,
)
if err != nil {
var mysqlErr *mysql.MySQLError
if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
reviewJSON(w, http.StatusConflict, map[string]string{"error": "You have already reviewed this member"})
return
}
reviewJSON(w, http.StatusInternalServerError, map[string]string{"error": "Could not save review"})
return
}

reviewID, err := result.LastInsertId()
if err != nil {
reviewJSON(w, http.StatusInternalServerError, map[string]string{"error": "Review saved, but its ID could not be retrieved"})
return
}

var review ReviewResponse
err = db.QueryRowContext(
r.Context(),
`SELECT rv.id, rv.member_id, u.full_name,
        rv.rating, COALESCE(rv.comment, ''), rv.created_at
 FROM reviews rv JOIN users u ON u.id = rv.user_id
 WHERE rv.id = ?`,
reviewID,
).Scan(
&review.ID, &review.MemberID, &review.ReviewerName,
&review.Rating, &review.Comment, &review.CreatedAt,
)

if err != nil {
reviewJSON(w, http.StatusCreated, map[string]interface{}{
"message": "Review submitted successfully",
"id": reviewID,
})
return
}

reviewJSON(w, http.StatusCreated, map[string]interface{}{
"message": "Review submitted successfully",
"review": review,
})
}
