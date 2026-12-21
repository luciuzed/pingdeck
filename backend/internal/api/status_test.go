package api

import (
	"testing"

	"pingdeck/internal/store"
)

func TestOverallStatus(t *testing.T) {
	cases := []struct {
		states []string
		want   string
	}{
		{nil, "pending"},
		{[]string{"paused", "pending"}, "pending"},
		{[]string{"up", "paused"}, "operational"},
		{[]string{"up", "down"}, "partial_outage"},
		{[]string{"down", "paused"}, "major_outage"},
	}
	for _, tc := range cases {
		var monitors []store.Status
		for _, state := range tc.states {
			monitors = append(monitors, store.Status{State: state})
		}
		if got := overallStatus(monitors); got != tc.want {
			t.Errorf("states %v: got %s, want %s", tc.states, got, tc.want)
		}
	}
}
