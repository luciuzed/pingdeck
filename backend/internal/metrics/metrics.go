package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	checks = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "pingdeck_checks_total",
		Help: "Saved checks by monitor ID and result.",
	}, []string{"monitor", "result"})

	duration = promauto.NewHistogram(prometheus.HistogramOpts{
		Name: "pingdeck_check_duration_seconds",
		Help: "Time to receive response headers or a request error.",
	})

	up = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "pingdeck_monitor_up",
		Help: "Whether the last check matched the expected HTTP status.",
	}, []string{"monitor"})

	requests = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "pingdeck_http_requests_total",
		Help: "HTTP requests by route and response code.",
	}, []string{"route", "code"})

	requestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name: "pingdeck_http_request_duration_seconds",
		Help: "Time spent serving HTTP requests.",
	}, []string{"route"})
)

func Handler() http.Handler {
	return promhttp.Handler()
}

func Request(route string, code int, elapsed time.Duration) {
	requests.WithLabelValues(route, strconv.Itoa(code)).Inc()
	requestDuration.WithLabelValues(route).Observe(elapsed.Seconds())
}

func Check(id int64, ok bool, latencyMS int) {
	result := "failure"
	if ok {
		result = "success"
	}
	checks.WithLabelValues(strconv.FormatInt(id, 10), result).Inc()
	duration.Observe(float64(latencyMS) / 1000)
	SetStatus(id, ok)
}

func SetStatus(id int64, ok bool) {
	gauge := up.WithLabelValues(strconv.FormatInt(id, 10))
	if ok {
		gauge.Set(1)
	} else {
		gauge.Set(0)
	}
}

func Forget(id int64) {
	label := strconv.FormatInt(id, 10)
	up.DeleteLabelValues(label)
	checks.DeleteLabelValues(label, "success")
	checks.DeleteLabelValues(label, "failure")
}
