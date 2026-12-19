package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func request(h http.Handler, method, path, body, auth string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Authorization", auth)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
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
	for method, path := range map[string]string{"POST": "/api/monitors", "PATCH": "/api/monitors/1", "DELETE": "/api/monitors/1"} {
		if request(h, method, path, "", "").Code != 401 {
			t.Errorf("%s missing auth", method)
		}
	}
}
