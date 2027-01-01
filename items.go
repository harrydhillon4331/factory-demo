package demo

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

func Handler() http.Handler {
	limit := 100
	if value, set := os.LookupEnv("MAX_PAGE_SIZE"); set {
		n, err := strconv.Atoi(value)
		if err != nil || n < 1 {
			log.Printf("warning: invalid MAX_PAGE_SIZE %q; using 100", value)
		} else {
			limit = n
		}
	}
	defaultSize := 20
	if limit < defaultSize {
		defaultSize = limit
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})
	mux.HandleFunc("GET /items", func(w http.ResponseWriter, r *http.Request) {
		size := defaultSize
		if r.URL.Query().Has("page_size") {
			n, err := strconv.Atoi(r.URL.Query().Get("page_size"))
			if err != nil || n < 0 || n > limit {
				http.Error(w, "invalid page size", http.StatusBadRequest)
				return
			}
			if n != 0 {
				size = n
			}
		}
		fmt.Fprint(w, size)
	})
	return mux
}
