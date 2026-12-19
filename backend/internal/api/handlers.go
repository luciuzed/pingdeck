package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"pingdeck/internal/store"
)

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
	dec.DisallowUnknownFields()
	if dec.Decode(v) != nil || dec.Decode(new(any)) != io.EOF {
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

func valid(w http.ResponseWriter, name *string, interval *int) bool {
	if name != nil {
		*name = strings.TrimSpace(*name)
		if *name == "" || len(*name) > 120 {
			fail(w, 400, "name must be 1 to 120 bytes")
			return false
		}
	}
	if interval != nil && (*interval < 30 || *interval > 2147483647) {
		fail(w, 400, "interval_sec must be between 30 and 2147483647")
		return false
	}
	return true
}

func (s server) create(w http.ResponseWriter, r *http.Request) {
	in := struct {
		Name     string `json:"name"`
		URL      string `json:"url"`
		Interval int    `json:"interval_sec"`
		Expected int    `json:"expected_code"`
	}{Interval: 60, Expected: 200}
	if !decode(w, r, &in) || !valid(w, &in.Name, &in.Interval) {
		return
	}
	in.URL = strings.TrimSpace(in.URL)
	u, err := url.Parse(in.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil {
		fail(w, 400, "expected an HTTP or HTTPS URL without credentials")
		return
	}
	if in.Expected < 100 || in.Expected > 599 {
		fail(w, 400, "invalid expected_code")
		return
	}
	m, err := s.db.Create(r.Context(), store.Monitor{Name: in.Name, URL: in.URL, Interval: in.Interval, Expected: in.Expected})
	if err != nil {
		dbError(w, err)
		return
	}
	write(w, 201, m)
}

func (s server) update(w http.ResponseWriter, r *http.Request) {
	id, ok := monitorID(w, r)
	if !ok {
		return
	}
	var in struct {
		Name     *string `json:"name"`
		Interval *int    `json:"interval_sec"`
		Active   *bool   `json:"active"`
	}
	if !decode(w, r, &in) || !valid(w, in.Name, in.Interval) {
		return
	}
	if in.Name == nil && in.Interval == nil && in.Active == nil {
		fail(w, 400, "no changes supplied")
		return
	}
	m, err := s.db.Update(r.Context(), id, in.Name, in.Interval, in.Active)
	if err != nil {
		dbError(w, err)
		return
	}
	write(w, 200, m)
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

func overall(monitors []store.Status) string {
	var up, down int
	for _, m := range monitors {
		switch m.State {
		case "up":
			up++
		case "down":
			down++
		}
	}
	switch {
	case down > 0 && up == 0:
		return "major_outage"
	case down > 0:
		return "partial_outage"
	case up > 0:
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
	write(w, 200, map[string]any{"state": overall(monitors), "monitors": monitors})
}
