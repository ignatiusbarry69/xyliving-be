package middleware

import (
	"fmt"
	"net"
	"net/http"
	"time"

	"xyliving-be/services/api-gateway/internal/response"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/redis/go-redis/v9"
)

func RateLimiter(rdb *redis.Client, limit int, window time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			ctx := r.Context()

			// ✅ Get IP from RealIP middleware (via RemoteAddr)
			ip := r.RemoteAddr
			host, _, err := net.SplitHostPort(ip)
			if err == nil {
				ip = host
			}

			// fallback safety
			if ip == "" {
				ip = "unknown"
			}

			// ✅ Get RequestID from Chi context
			reqID := chimw.GetReqID(r.Context())

			// ✅ key per route + ip
			key := fmt.Sprintf("rl:%s:%s", r.URL.Path, ip)

			now := time.Now().Unix()
			windowStart := now - int64(window.Seconds())

			pipe := rdb.TxPipeline()

			// remove old requests
			pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprint(windowStart))

			// add current request
			pipe.ZAdd(ctx, key, redis.Z{
				Score:  float64(now),
				Member: fmt.Sprintf("%d-%s", now, reqID),
			})

			// count requests
			countCmd := pipe.ZCard(ctx, key)

			// set expiry
			pipe.Expire(ctx, key, window)

			_, err = pipe.Exec(ctx)
			if err != nil {
				response.JSONError(w, 500, "rate limiter error", "INTERNAL_ERROR")
				return
			}

			// enforce limit
			if countCmd.Val() >= int64(limit) {
				response.JSONError(w, 429, "too many requests", "RATE_LIMITED")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
