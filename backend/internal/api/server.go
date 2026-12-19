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

type server struct {
	db *store.Store
}

func New(db *store.Store, token, commit, buildTime string) http.Handler {
	s := server{db: db}
	mux := http.NewServeMux()

	// Keep method errors in the same JSON format as the rest of the API.
	get := func(path string, handler http.HandlerFunc) {
		mux.HandleFunc("GET "+path, handler)
		mux.HandleFunc(path, methodNotAllowed("GET, HEAD"))
	}

	get("/healthz", health)
	get("/readyz", s.ready)
	get("/metrics", metrics.Handler().ServeHTTP)
	get("/api/version", func(w http.ResponseWriter, r *http.Request) {
		write(w, 200, map[string]string{"commit": commit, "build_time": buildTime})
	})
	get("/api/status", s.status)
	get("/api/monitors/{id}/latency", s.latency)
	get("/api/admin/session", admin(token, session))

	mux.HandleFunc("POST /api/monitors", admin(token, s.create))
	mux.HandleFunc("PATCH /api/monitors/{id}", admin(token, s.update))
	mux.HandleFunc("DELETE /api/monitors/{id}", admin(token, s.delete))
	mux.HandleFunc("/api/monitors", methodNotAllowed("POST"))
	mux.HandleFunc("/api/monitors/{id}", methodNotAllowed("PATCH, DELETE"))
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fail(w, 404, "not found")
	})
	return trackRequests(mux)
}

func methodNotAllowed(methods string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", methods)
		fail(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

func health(w http.ResponseWriter, r *http.Request) {
	write(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s server) ready(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	if err := s.db.Ping(ctx); err != nil {
		fail(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	health(w, r)
}

func session(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusNoContent)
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
