package middleware

import (
	"log/slog"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/Jaixxer/orchestrator/internal/utils"
	"golang.org/x/time/rate"
)

func RateLimitMiddleware() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		type client struct {
			limiter  *rate.Limiter
			lastSeen time.Time
		}
		var (
			mux     sync.Mutex
			clients = make(map[string]*client)
		)
		go func() {
			for {
				time.Sleep(time.Minute)
				mux.Lock()
				for ip, client := range clients {
					if time.Since(client.lastSeen) > time.Minute {
						delete(clients, ip)
					}
				}
				mux.Unlock()
			}

		}()

		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				slog.Error("Port Split Error")
				utils.RespondError(w, 500, "Internal Server Error")
				return
			}
			mux.Lock()
			if _, found := clients[ip]; !found {
				clients[ip] = &client{limiter: rate.NewLimiter(8, 4)}
			}
			clients[ip].lastSeen = time.Now()

			if !clients[ip].limiter.Allow() {
				mux.Unlock()
				utils.RespondError(w, 429, "Too many requests!")
				return
			}
			mux.Unlock()
			next.ServeHTTP(w, r)
		})
	}
}
