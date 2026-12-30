package demo

import (
	"fmt"
	"net/http"
	"os"
	"strconv"
)

func Handler() http.Handler {
	limit, err := strconv.Atoi(os.Getenv("MAX_PAGE_SIZE"))
	if err != nil || limit < 1 {
		limit = 100
	}
	defaultSize := 20
	if limit < defaultSize {
		defaultSize = limit
	}
	mux := http.NewServeMux()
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
