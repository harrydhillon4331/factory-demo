package demo

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPageSizeLimit(t *testing.T) {
	for _, tc := range []struct {
		query  string
		status int
		body   string
	}{
		{"75", http.StatusOK, "75"},
		{"76", http.StatusOK, "76"},
		{"80", http.StatusOK, "80"},
		{"81", http.StatusBadRequest, "invalid page size\n"},
		{"100", http.StatusBadRequest, "invalid page size\n"},
		{"101", http.StatusBadRequest, "invalid page size\n"},
	} {
		t.Run(tc.query, func(t *testing.T) {
			w := httptest.NewRecorder()
			Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items?page_size="+tc.query, nil))
			if w.Code != tc.status || w.Body.String() != tc.body {
				t.Errorf("got %d %q, want %d %q", w.Code, w.Body.String(), tc.status, tc.body)
			}
		})
	}
}
