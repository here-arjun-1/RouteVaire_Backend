package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var HTTPRequestsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "http_requests_total",
	Help: "Total HTTP requests",
}, []string{"method", "path", "status"})

var HTTPRequestDuration = promauto.NewHistogramVec(prometheus.HistogramOpts{
	Name: "http_request_duration_seconds",
	Help: "HTTP request duration in seconds",
}, []string{"method", "path"})

var WebhookDeliveriesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "webhook_deliveries_total",
	Help: "Total webhook delivery attempts",
}, []string{"status"})

var WebhookDeliveryDuration = promauto.NewHistogram(prometheus.HistogramOpts{
	Name: "webhook_delivery_duration_seconds",
	Help: "Webhook delivery duration in seconds",
})
