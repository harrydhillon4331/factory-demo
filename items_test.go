package demo

import (
	"net/http/httptest"
	"testing"
)

func TestPageSize(t *testing.T) {
	for _, tc := range []struct {
		query  string
		status int
		body   string
	}{
		{"", 200, "20"}, {"?page_size=0", 200, "20"}, {"?page_size=7", 200, "7"},
		{"?page_size=abc", 400, `{"error":"page size must be a whole number from 0 to 100"}` + "\n"}, {"?page_size=", 400, `{"error":"page size must be a whole number from 0 to 100"}` + "\n"},
	} {
		w := httptest.NewRecorder()
		Handler().ServeHTTP(w, httptest.NewRequest("GET", "/items"+tc.query, nil))
		if w.Code != tc.status || w.Body.String() != tc.body {
			t.Errorf("%s: %d %q", tc.query, w.Code, w.Body.String())
		}
	}
}
