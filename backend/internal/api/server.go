package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"pingdeck/internal/metrics"
	"pingdeck/internal/store"
)

type server struct{ db *store.Store }

func New(db *store.Store, token, commit, buildTime string) http.Handler {
	s := server{db}
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", metrics.Handler())
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		write(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.Ping(ctx); err != nil {
			fail(w, 503, "database unavailable")
			return
		}
		write(w, 200, map[string]bool{"ok": true})
	})
	mux.HandleFunc("GET /api/version", func(w http.ResponseWriter, r *http.Request) {
		write(w, 200, map[string]string{"commit": commit, "build_time": buildTime})
	})
	mux.HandleFunc("GET /api/status", s.status)
	mux.HandleFunc("GET /api/admin/session", admin(token, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.HandleFunc("GET /api/monitors/{id}/latency", s.latency)
	mux.HandleFunc("POST /api/monitors", admin(token, s.create))
	mux.HandleFunc("PATCH /api/monitors/{id}", admin(token, s.update))
	mux.HandleFunc("DELETE /api/monitors/{id}", admin(token, s.delete))
	for path, methods := range map[string]string{
		"/metrics":           "GET, HEAD",
		"/api/admin/session": "GET, HEAD",
		"/healthz":           "GET, HEAD", "/readyz": "GET, HEAD",
		"/api/version": "GET, HEAD", "/api/status": "GET, HEAD",
		"/api/monitors": "POST", "/api/monitors/{id}": "PATCH, DELETE",
		"/api/monitors/{id}/latency": "GET, HEAD",
	} {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Allow", methods)
			fail(w, 405, "method not allowed")
		})
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fail(w, 404, "not found")
	})
	return logRequests(mux)
}

func write(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("write response", "error", err)
	}
}

func fail(w http.ResponseWriter, code int, msg string) {
	write(w, code, map[string]string{"error": msg})
}

func dbError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, sql.ErrNoRows):
		fail(w, 404, "monitor not found")
	case errors.Is(err, store.ErrLimit):
		fail(w, 409, err.Error())
	default:
		slog.Error("database query failed", "error", err)
		fail(w, 500, "internal server error")
	}
}
