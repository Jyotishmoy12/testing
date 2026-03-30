package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	UploadsTotal = promauto.NewCounter(prometheus.CounterOpts{
		Name: "asset_engine_uploads_total",
		Help: "The total number of processed uploads to R2 and ES",
	})
	RateLimitHits = promauto.NewCounter(prometheus.CounterOpts{
		Name: "asset_engine_rate_limit_hits_total",
		Help: "The total number of blocked uploads due to Redis rate limiting",
	})
)
