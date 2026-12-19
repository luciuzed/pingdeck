package api

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"pingdeck/internal/store"
)

func decodeJSON(w http.ResponseWriter, r *http.Request, input any) bool {
	const maxBodyBytes = 8 * 1024
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	// A second value or trailing garbage would otherwise be silently ignored.
	if decoder.Decode(input) != nil || decoder.Decode(new(any)) != io.EOF {
		fail(w, 400, "expected a single JSON object with valid fields")
		return false
	}
	return true
}

func monitorID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		fail(w, 400, "invalid monitor id")
		return 0, false
	}
	return id, true
}

// PATCH can omit either field. Trim before counting bytes so the limit
// applies to the exact name stored in PostgreSQL.
func prepareMonitorFields(name *string, interval *int) error {
	if name != nil {
		*name = strings.TrimSpace(*name)
		if *name == "" || len(*name) > 120 {
			return errors.New("name must be 1 to 120 bytes")
		}
	}
	if interval != nil && (*interval < 30 || *interval > math.MaxInt32) {
		return errors.New("interval_sec must be between 30 and 2147483647")
	}
	return nil
}

func validMonitorURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

func (s server) create(w http.ResponseWriter, r *http.Request) {
	input := struct {
		Name     string `json:"name"`
		URL      string `json:"url"`
		Interval int    `json:"interval_sec"`
		Expected int    `json:"expected_code"`
	}{Interval: 60, Expected: http.StatusOK}
	if !decodeJSON(w, r, &input) {
		return
	}
	if err := prepareMonitorFields(&input.Name, &input.Interval); err != nil {
		fail(w, 400, err.Error())
		return
	}

	input.URL = strings.TrimSpace(input.URL)
	if !validMonitorURL(input.URL) {
		fail(w, 400, "expected an HTTP or HTTPS URL without credentials")
		return
	}
	if input.Expected < 100 || input.Expected > 599 {
		fail(w, 400, "invalid expected_code")
		return
	}

	monitor := store.Monitor{
		Name:     input.Name,
		URL:      input.URL,
		Interval: input.Interval,
		Expected: input.Expected,
	}
	created, err := s.db.Create(r.Context(), monitor)
	if err != nil {
		dbError(w, err)
		return
	}
	write(w, 201, created)
}

func (s server) update(w http.ResponseWriter, r *http.Request) {
	id, ok := monitorID(w, r)
	if !ok {
		return
	}
	var input struct {
		Name     *string `json:"name"`
		Interval *int    `json:"interval_sec"`
		Active   *bool   `json:"active"`
	}
	if !decodeJSON(w, r, &input) {
		return
	}
	if input.Name == nil && input.Interval == nil && input.Active == nil {
		fail(w, 400, "no changes supplied")
		return
	}
	if err := prepareMonitorFields(input.Name, input.Interval); err != nil {
		fail(w, 400, err.Error())
		return
	}

	updated, err := s.db.Update(r.Context(), id, input.Name, input.Interval, input.Active)
	if err != nil {
		dbError(w, err)
		return
	}
	write(w, 200, updated)
}

func (s server) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := monitorID(w, r)
	if !ok {
		return
	}
	if err := s.db.Delete(r.Context(), id); err != nil {
		dbError(w, err)
		return
	}
	w.WriteHeader(204)
}

func (s server) latency(w http.ResponseWriter, r *http.Request) {
	id, ok := monitorID(w, r)
	if !ok {
		return
	}
	span := r.URL.Query().Get("range")
	if span == "" {
		span = "24h"
	}
	if span != "24h" && span != "7d" {
		fail(w, 400, "range must be 24h or 7d")
		return
	}
	points, err := s.db.Latency(r.Context(), id, span)
	if err != nil {
		dbError(w, err)
		return
	}
	write(w, 200, points)
}

func overallStatus(monitors []store.Status) string {
	var hasUp, hasDown bool
	for _, monitor := range monitors {
		switch monitor.State {
		case "up":
			hasUp = true
		case "down":
			hasDown = true
		}
	}
	switch {
	case hasUp && hasDown:
		return "partial_outage"
	case hasDown:
		return "major_outage"
	case hasUp:
		return "operational"
	default:
		return "pending"
	}
}

func (s server) status(w http.ResponseWriter, r *http.Request) {
	monitors, err := s.db.Status(r.Context())
	if err != nil {
		dbError(w, err)
		return
	}
	write(w, 200, map[string]any{"state": overallStatus(monitors), "monitors": monitors})
}
