package urls

import (
	"context"
	"shortify/internal/infra/logger"
	"shortify/internal/metrics"
	"time"
)

type URLService struct {
	repo  URLRepository
	cache Cache
}

func NewURLService(repo URLRepository, cache Cache) *URLService {
	return &URLService{
		repo:  repo,
		cache: cache,
	}
}

func (s *URLService) CreateShortURL(ctx context.Context, url URL) (string, error) {
	shortCode, err := s.repo.Create(ctx, url)

	if err != nil {
		logger.Logger.Errorf("[URLService][CreateShortURL]Error creating short URL: %v", err)
		return "", err
	}
	err = s.cache.Set(ctx, shortCode, url.LongURL, 4*time.Hour)
	if err != nil {
		logger.Logger.Errorf("[URLService][CreateShortURL]Error caching short URL: %v", err)
	}
	metrics.IncShortURLCreated()
	return shortCode, nil
}

func (s *URLService) GetOriginalURL(ctx context.Context, shortCode string) (longURL string, err error) {
	cachedURL, err := s.cache.Get(ctx, shortCode)
	if err != nil {
		logger.Logger.Errorf("[URLService][GetOriginalURL]Error fetching from cache: %v", err)
	} else if cachedURL != nil {
		//TODO: Add metrics for cache hit/miss, send the click event to clickhouse, update last_clicked_at in DB with the batch jobs
		return cachedURL.(string), nil
	}

	url, err := s.repo.GetByCode(ctx, shortCode)
	// s.cache.Set(ctx, shortCode, url.LongURL, 4*time.Hour)
	if err != nil {
		logger.Logger.Errorf("[URLService][GetOriginalURL]Error fetching original URL: %v", err)
		return "", err
	}
	//TODO: Add metrics for cache hit/miss, send the click event to clickhouse, update last_clicked_at in DB with the batch jobs
	metrics.IncRedirect()
	return url.LongURL, err
}

func (s *URLService) DeleteShortURL(ctx context.Context, shortCode string, userID *int64) error {
	return s.repo.DeleteURL(ctx, shortCode, *userID)
}

func (s *URLService) ListURLs(ctx context.Context, userID *int64) ([]URL, error) {
	return s.repo.ListByUserID(ctx, *userID)
}

func (s *URLService) UpdateShortURL(ctx context.Context, shortCode string, newLongURL string, userID *int64) error {
	return s.repo.UpdateLongURL(ctx, shortCode, newLongURL, *userID)
}
