package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pingdeck/internal/metrics"
)

func TestMonitorFields(t *testing.T) {
	for _, tc := range []struct {
		name    string
		seconds int
		valid   bool
	}{
		{" site ", 30, true},
		{strings.Repeat("é", 60), 2_147_483_647, true},
		{strings.Repeat("é", 60) + "a", 30, false},
		{"  ", 60, false},
		{"site", 29, false},
	} {
		name := tc.name
		err := prepareMonitorFields(&name, &tc.seconds)
		if (err == nil) != tc.valid {
			t.Errorf("name %q at %ds: expected valid=%t, got error %v", tc.name, tc.seconds, tc.valid, err)
		}
		if err == nil && name != strings.TrimSpace(tc.name) {
			t.Errorf("name %q was not trimmed", name)
		}
	}
}

func TestMetrics(t *testing.T) {
	h := New(nil, "secret", "abc", "now")
	request(h, "GET", "/api/monitors/4521/latency?range=invalid", "", "")
	metrics.Check(42, true, 100)
	metrics.Check(42, false, 50)
	defer metrics.Forget(42)

	response := request(h, "GET", "/metrics", "", "")
	body := response.Body.String()
	for _, sample := range []string{
		`pingdeck_checks_total{monitor="42",result="success"} 1`,
		`pingdeck_checks_total{monitor="42",result="failure"} 1`,
		`pingdeck_monitor_up{monitor="42"} 0`,
		"pingdeck_check_duration_seconds_count",
		`pingdeck_http_requests_total{code="400",route="GET /api/monitors/{id}/latency"}`,
		"pingdeck_http_request_duration_seconds_count",
		"go_goroutines",
	} {
		if !strings.Contains(body, sample) {
			t.Errorf("missing metric %s", sample)
		}
	}
	if strings.Contains(body, "/monitors/4521") {
		t.Error("raw URL leaked into route labels")
	}
	metrics.Forget(42)
	if strings.Contains(request(h, "GET", "/metrics", "", "").Body.String(), `monitor="42"`) {
		t.Error("removed monitor is still exported")
	}
}

func request(h http.Handler, method, path, body, auth string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Authorization", auth)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestAdminSession(t *testing.T) {
	h := New(nil, "secret", "abc", "now")
	for auth, want := range map[string]int{"": 401, "Bearer wrong": 401, "Bearer secret": 204} {
		w := request(h, "GET", "/api/admin/session", "", auth)
		if w.Code != want {
			t.Errorf("session check returned %d, want %d", w.Code, want)
		}
	}
}

func TestAdmin(t *testing.T) {
	h := admin("secret", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	for _, tc := range []struct {
		header string
		want   int
	}{
		{"", 401}, {"secret", 401}, {"Basic secret", 401}, {"Bearer wrong!", 401},
		{"Bearer secret ", 401}, {"Bearer secret", 204}, {"bearer secret", 204},
	} {
		if got := request(h, "POST", "/", "", tc.header).Code; got != tc.want {
			t.Errorf("%q: got %d, want %d", tc.header, got, tc.want)
		}
	}
}

func TestAllowedMethods(t *testing.T) {
	handler := New(nil, "secret", "abc", "now")
	for path, want := range map[string]string{
		"/api/status":             "GET, HEAD",
		"/api/monitors":           "POST",
		"/api/monitors/1":         "PATCH, DELETE",
		"/api/monitors/1/latency": "GET, HEAD",
	} {
		response := request(handler, "PUT", path, "", "")
		if response.Code != 405 || response.Header().Get("Allow") != want {
			t.Errorf("PUT %s: expected 405 and Allow %q", path, want)
		}
	}
}

func TestRoutes(t *testing.T) {
	h := New(nil, "secret", "abc", "now")
	for _, tc := range []struct {
		method, path, body string
		want               int
	}{
		{"GET", "/healthz", "", 200},
		{"GET", "/unknown", "", 404},
		{"PUT", "/api/monitors/1", "", 405},
		{"GET", "/api/version", "", 200},
		{"POST", "/api/monitors", `{"name":"a","url":"ftp://example.org"}`, 400},
		{"POST", "/api/monitors", `{"name":"a","url":"https://example.org","interval_sec":29}`, 400},
		{"POST", "/api/monitors", `{"name":"a","url":"https://example.org","interval_sec":2147483648}`, 400},
		{"POST", "/api/monitors", `{"name":"a","url":"https://example.org","expected_code":600}`, 400},
		{"PATCH", "/api/monitors/1", `{}`, 400},
		{"POST", "/api/monitors", `{"name":" ","url":"https://example.org"}`, 400},
		{"POST", "/api/monitors", `{"name":"a","url":"https://user:pass@example.org"}`, 400},
		{"PATCH", "/api/monitors/1", `{"active":false}{}`, 400},
		{"PATCH", "/api/monitors/1", `{"url":"https://example.org"}`, 400},
		{"DELETE", "/api/monitors/0", "", 400},
		{"GET", "/api/monitors/1/latency?range=1y", "", 400},
	} {
		w := request(h, tc.method, tc.path, tc.body, "Bearer secret")
		if w.Code != tc.want || !json.Valid(w.Body.Bytes()) {
			t.Errorf("%s %s: %d %s", tc.method, tc.path, w.Code, w.Body)
		}
	}
}

func TestMonitorChangesRequireAuthentication(t *testing.T) {
	h := New(nil, "secret", "abc", "now")
	for method, path := range map[string]string{
		"POST":   "/api/monitors",
		"PATCH":  "/api/monitors/1",
		"DELETE": "/api/monitors/1",
	} {
		if request(h, method, path, "", "").Code != 401 {
			t.Errorf("%s missing auth", method)
		}
	}
}
