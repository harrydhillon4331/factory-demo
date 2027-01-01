package demo

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestPageSizeLimit(t *testing.T) {
	for _, tc := range []struct {
		query  string
		status int
		body   string
	}{
		{"90", http.StatusOK, "90"},
		{"91", http.StatusBadRequest, "invalid page size\n"},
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
		{"large limit", "150", "?page_size=91", "invalid page size\n", http.StatusBadRequest},
		{"invalid", "abc", "?page_size=101", "invalid page size\n", http.StatusBadRequest},
		{"zero", "0", "?page_size=90", "90", http.StatusOK},
		{"negative", "-1", "?page_size=90", "90", http.StatusOK},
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

func TestPageSizeLimitWarning(t *testing.T) {
	var output bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(previous) })

	for _, tc := range []struct {
		name, value  string
		set, warning bool
	}{
		{"unset", "", false, false},
		{"empty", "", true, true},
		{"invalid", "abc", true, true},
		{"zero", "0", true, true},
		{"negative", "-1", true, true},
		{"valid", "10", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("MAX_PAGE_SIZE", tc.value)
			if !tc.set {
				if err := os.Unsetenv("MAX_PAGE_SIZE"); err != nil {
					t.Fatal(err)
				}
			}
			output.Reset()
			Handler()
			got := output.String()
			if tc.warning && (!strings.Contains(got, "warning") || !strings.Contains(got, "MAX_PAGE_SIZE") || !strings.Contains(got, "90")) {
				t.Errorf("expected warning about MAX_PAGE_SIZE and fallback, got %q", got)
			}
			if !tc.warning && got != "" {
				t.Errorf("unexpected log output: %q", got)
			}
		})
	}
}
