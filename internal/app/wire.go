package app

import (
	"fmt"
	"shortify/internal/domain/urls"
	"shortify/internal/infra/cache"
	"shortify/internal/infra/db"
	"shortify/internal/metrics"

	"github.com/prometheus/client_golang/prometheus"
)

type Dependencies struct {
	URLService         *urls.URLService
	PrometheusRegistry *prometheus.Registry
}

func BuildDependencies() (*Dependencies, error) {
	dbProvider, err := db.NewDBProvider()
	if err != nil {
		return nil, fmt.Errorf("init db provider: %w", err)
	}

	redisCache, err := cache.NewRedisCache()
	if err != nil {
		return nil, fmt.Errorf("init redis cache: %w", err)
	}

	urlRepo := db.NewPostgresURLRepository(dbProvider)
	urlService := urls.NewURLService(urlRepo, redisCache)

	return &Dependencies{
		URLService:         urlService,
		PrometheusRegistry: metrics.NewPrometheusMetrics(),
	}, nil
}
