package demo

import (
	"fmt"
	"net/http"
	"strconv"
)

func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items", func(w http.ResponseWriter, r *http.Request) {
		size := 20
		if r.URL.Query().Has("page_size") {
			n, err := strconv.Atoi(r.URL.Query().Get("page_size"))
			if err != nil || n < 0 || n > 100 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				fmt.Fprintln(w, `{"error":"page size must be a whole number from 0 to 101"}`)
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
