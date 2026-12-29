package demo

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestInvalidPageSizeJSON(t *testing.T) {
	for _, value := range []string{"abc", "", "-1", "101"} {
		t.Run(value, func(t *testing.T) {
			w := httptest.NewRecorder()
			Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items?page_size="+value, nil))
			if w.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", w.Code, http.StatusBadRequest)
			}
			if got := w.Header().Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
			var body map[string]string
			if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid JSON: %v", err)
			}
			if len(body) != 1 || body["error"] != "page size must be a whole number from 0 to 50" {
				t.Errorf("body = %#v", body)
			}
		})
	}
}

func TestPageSizeErrorMessage(t *testing.T) {
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items?page_size=101", nil))
	var body struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Error != "page size must be a whole number from 0 to 50" {
		t.Errorf("error = %q", body.Error)
	}
}

func TestPageSizeErrorMessageForNonInteger(t *testing.T) {
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items?page_size=1.5", nil))
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "page size must be a whole number from 0 to 50" {
		t.Errorf("error = %q", body["error"])
	}
}

func TestPageSizeErrorMessageForAboveLimit(t *testing.T) {
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items?page_size=102", nil))
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "page size must be a whole number from 0 to 50" {
		t.Errorf("error = %q", body["error"])
	}
}

func TestPageSizeErrorMessageForEmptyValue(t *testing.T) {
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items?page_size=", nil))
	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["error"] != "page size must be a whole number from 0 to 50" {
		t.Errorf("error = %q", body["error"])
	}
}
