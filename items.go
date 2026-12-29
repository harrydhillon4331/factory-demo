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
