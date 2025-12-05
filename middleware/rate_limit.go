package middleware

import (
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"
)

type clientData struct {
	count       int
	windowStart time.Time
}

type rateLimiter struct {
	mu         sync.Mutex
	clients    map[string]*clientData
	limit      int           // Max requests
	windowSize time.Duration // Window duration
}

func NewRateLimiter(limit int, windowSize time.Duration) *rateLimiter {
	return &rateLimiter{
		clients:    make(map[string]*clientData),
		limit:      limit,
		windowSize: windowSize,
	}
}

func (rl *rateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip, _, err := net.SplitHostPort(r.RemoteAddr)
		if err != nil {
			// fallback: treat whole RemoteAddr as key
			ip = r.RemoteAddr
		}

		now := time.Now()

		rl.mu.Lock()
		data, exits := rl.clients[ip]
		if !exits {
			data = &clientData{
				count:       1,
				windowStart: now,
			}
			rl.clients[ip] = data
			rl.mu.Unlock()
		} else {
			// check window
			if now.Sub(data.windowStart) > rl.windowSize {
				// new window
				data.count = 1
				data.windowStart = now
				rl.mu.Unlock()
			} else {
				if data.count >= rl.limit {
					rl.mu.Unlock()

					w.WriteHeader(http.StatusTooManyRequests)
					fmt.Fprintln(w, "Too Many Requests - slow donw")
					return
				}
				data.count++
				rl.mu.Unlock()
			}
		}
		next.ServeHTTP(w, r)
	})
}
