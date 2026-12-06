package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestValidHospitalType(t *testing.T) {
	tests := []struct {
		value string
		want  bool
	}{
		{"", true},
		{"government", true},
		{"private", true},
		{"clinic", false},
		{"Government", false},
	}

	for _, test := range tests {
		if got := validHospitalType(test.value); got != test.want {
			t.Errorf("validHospitalType(%q) = %v, want %v", test.value, got, test.want)
		}
	}
}

func TestHospitalListRejectsInvalidType(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/hospitals?hospital_type=clinic", nil)
	rec := httptest.NewRecorder()

	hospitalListHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestHospitalListRejectsLongQuery(t *testing.T) {
	longQuery := make([]byte, 201)
	for i := range longQuery {
		longQuery[i] = 'a'
	}

	req := httptest.NewRequest(http.MethodGet, "/api/hospitals?q="+string(longQuery), nil)
	rec := httptest.NewRecorder()

	hospitalListHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusBadRequest)
	}
}

func TestHospitalListRejectsNonGet(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/hospitals", nil)
	rec := httptest.NewRecorder()

	hospitalListHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("got status %d, want %d", rec.Code, http.StatusMethodNotAllowed)
	}
}
