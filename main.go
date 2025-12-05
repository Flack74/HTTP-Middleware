package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/HTTP-Middleware/handlers"
	"github.com/HTTP-Middleware/middleware"
	"github.com/HTTP-Middleware/utils"
)

func main() {
	fmt.Println("Your API key: ", utils.API_KEY)

	mux := http.NewServeMux()
	rl := middleware.NewRateLimiter(5, 10*time.Second) // 5 requests per 10 seconds per IP

	// /home -> RateLimit -> Logging -> handler
	home := rl.Middleware(middleware.LoggingMiddleware(handlers.HomeHandler()))
	mux.Handle("GET /home", home)

	// /dashboard -> RateLimit -> Logging -> Auth -> handler
	dashboard := rl.Middleware(middleware.LoggingMiddleware(middleware.AuthMiddleware(handlers.DashboardHandler())))
	mux.Handle("GET /dashboard", dashboard)

	err := http.ListenAndServe(":8000", mux)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Server is started at 8000")
}
