package handlers

import (
	"fmt"
	"net/http"
)

func HomeHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "This is the home handler.")
	})
}
