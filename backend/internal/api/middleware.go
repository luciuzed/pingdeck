package api

import (
	"crypto/subtle"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"pingdeck/internal/metrics"
)

func admin(token string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scheme, value, ok := strings.Cut(r.Header.Get("Authorization"), " ")
		isBearer := ok && strings.EqualFold(scheme, "Bearer")
		matches := subtle.ConstantTimeCompare([]byte(value), []byte(token)) == 1
		if !isBearer || token == "" || !matches {
			w.Header().Set("WWW-Authenticate", "Bearer")
			fail(w, 401, "unauthorized")
			return
		}
		next(w, r)
	}
}

type response struct {
	http.ResponseWriter
	status int
}

func (w *response) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *response) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(b)
}

func trackRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		res := &response{ResponseWriter: w}
		defer func() {
			if v := recover(); v != nil {
				slog.Error("request panic", "panic", v)
				if res.status == 0 {
					fail(res, 500, "internal server error")
				}
			}
			elapsed := time.Since(start)
			metrics.Request(r.Pattern, res.status, elapsed)
		}()
		next.ServeHTTP(res, r)
	})
}
