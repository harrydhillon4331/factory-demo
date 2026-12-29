package demo

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNegativePageSize(t *testing.T) {
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items?page_size=-1", nil))
	if w.Code != http.StatusBadRequest || w.Body.String() != `{"error":"page size must be a whole number from 0 to 100"}`+"\n" {
		t.Errorf("negative page size: %d %q", w.Code, w.Body.String())
	}
}

func TestZeroPageSize(t *testing.T) {
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/items?page_size=0", nil))
	if w.Code != http.StatusOK || w.Body.String() != "20" {
		t.Errorf("zero page size: %d %q", w.Code, w.Body.String())
	}
}
