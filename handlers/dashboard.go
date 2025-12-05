package handlers

import (
	"fmt"
	"net/http"
)

// Protected
func DashboardHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "This is the dashboard handler")
	})
}
