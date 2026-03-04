package urls

import "context"

type URLRepository interface {
	Create(ctx context.Context, url URL) (string, error)
	GetByCode(ctx context.Context, shortCode string) (URL, error)
	UpdateLongURL(ctx context.Context, shortCode, newLongURL string, userID int64) error
	DeleteURL(ctx context.Context, shortCode string, userID int64) error
	ListByUserID(ctx context.Context, userID int64) ([]URL, error)
}
