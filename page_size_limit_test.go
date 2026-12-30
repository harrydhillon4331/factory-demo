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
		{"100", http.StatusOK, "100"},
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

func TestConfiguredPageSizeLimit(t *testing.T) {
	for _, tc := range []struct {
		name, value, query, body string
		status                   int
	}{
		{"small default", "10", "", "10", http.StatusOK},
		{"small zero", "10", "?page_size=0", "10", http.StatusOK},
		{"small limit", "10", "?page_size=11", "invalid page size\n", http.StatusBadRequest},
		{"large limit", "150", "?page_size=150", "150", http.StatusOK},
		{"invalid", "abc", "?page_size=101", "invalid page size\n", http.StatusBadRequest},
		{"zero", "0", "?page_size=100", "100", http.StatusOK},
		{"negative", "-1", "?page_size=100", "100", http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("MAX_PAGE_SIZE", tc.value)
			w := httptest.NewRecorder()
			Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items"+tc.query, nil))
			if w.Code != tc.status || w.Body.String() != tc.body {
				t.Errorf("got %d %q, want %d %q", w.Code, w.Body.String(), tc.status, tc.body)
			}
		})
	}
}
