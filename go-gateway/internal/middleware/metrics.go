package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "llm_gateway_http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "llm_gateway_http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: []float64{0.01, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10, 30, 60, 120},
		},
		[]string{"method", "path"},
	)

	httpActiveRequests = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "llm_gateway_http_active_requests",
			Help: "Number of currently active HTTP requests",
		},
	)

	// LLM 业务指标
	LLMTokensTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "llm_gateway_tokens_total",
			Help: "Total tokens processed",
		},
		[]string{"model", "provider", "direction"}, // direction: input/output
	)

	LLMRequestCostTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "llm_gateway_request_cost_total",
			Help: "Total cost of LLM requests (yuan)",
		},
		[]string{"model", "provider"},
	)

	LLMRequestRevenueTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "llm_gateway_request_revenue_total",
			Help: "Total revenue from LLM requests (yuan)",
		},
		[]string{"model", "provider"},
	)

	LLMFallbackTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "llm_gateway_fallback_total",
			Help: "Total number of fallback events",
		},
		[]string{"from_model", "to_model"},
	)

	LLMProviderErrors = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "llm_gateway_provider_errors_total",
			Help: "Total number of provider errors",
		},
		[]string{"provider", "error_type"},
	)

	LLMRequestLatency = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "llm_gateway_llm_request_duration_seconds",
			Help:    "LLM provider request duration in seconds",
			Buckets: []float64{0.1, 0.5, 1, 2, 5, 10, 30, 60, 120},
		},
		[]string{"model", "provider"},
	)

	LLMTTFTMs = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "llm_gateway_ttft_milliseconds",
			Help:    "Time to first token in milliseconds",
			Buckets: []float64{50, 100, 200, 500, 1000, 2000, 5000, 10000},
		},
		[]string{"model", "provider"},
	)
)

func init() {
	prometheus.MustRegister(
		httpRequestsTotal,
		httpRequestDuration,
		httpActiveRequests,
		LLMTokensTotal,
		LLMRequestCostTotal,
		LLMRequestRevenueTotal,
		LLMFallbackTotal,
		LLMProviderErrors,
		LLMRequestLatency,
		LLMTTFTMs,
	)
}

// Metrics Prometheus HTTP 请求指标中间件
func Metrics() gin.HandlerFunc {
	return func(c *gin.Context) {
		httpActiveRequests.Inc()
		start := time.Now()

		c.Next()

		duration := time.Since(start).Seconds()
		status := strconv.Itoa(c.Writer.Status())
		path := normalizePath(c.FullPath())

		httpRequestsTotal.WithLabelValues(c.Request.Method, path, status).Inc()
		httpRequestDuration.WithLabelValues(c.Request.Method, path).Observe(duration)
		httpActiveRequests.Dec()
	}
}

// normalizePath 归一化路径，避免高基数 label
func normalizePath(path string) string {
	if path == "" {
		return "unknown"
	}
	return path
}
