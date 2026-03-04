package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"shortify/internal/apperr"
	"shortify/internal/domain/urls"
	"shortify/internal/infra/logger"
	"shortify/internal/metrics"
	"time"
)

type PostgresURLRepository struct {
	dbProvider *PostgresDBProvider
}

func NewPostgresURLRepository(dbProvider *PostgresDBProvider) urls.URLRepository {
	return &PostgresURLRepository{
		dbProvider: dbProvider,
	}
}

func (r *PostgresURLRepository) Create(ctx context.Context, u urls.URL) (string, error) {
	var query string
	masterDB := r.dbProvider.GetMaster()
	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		metrics.ObserveDBQuery(
			"create_short_code",
			duration,
		)
	}()
	dbCtx, cancel := context.WithTimeout(ctx, r.dbProvider.GetQueryTimeout())
	defer cancel()

	var shortCode string
	if u.ShortCode != "" {
		query = `INSERT INTO urls (shortcode,long_url,user_id) VALUES ($1, $2, $3)`
		_, err := masterDB.ExecContext(dbCtx, query, u.ShortCode, u.LongURL, u.UserID)
		if err != nil {
			metrics.ObserveDBQueryError("create_short_code", err)
			return "", fmt.Errorf("[PostgresURLRepository][Create]Error inserting URL: %w", err)
		}
		shortCode = u.ShortCode
	} else {
		query = `INSERT INTO urls (shortcode, long_url, user_id) VALUES (base62_encode(nextval('shortcode_seq')), $1, $2) returning shortcode`

		err := masterDB.QueryRowxContext(dbCtx, query, u.LongURL, u.UserID).Scan(&shortCode)
		if err != nil {
			metrics.ObserveDBQueryError("create_short_code", err)
			return "", fmt.Errorf("[PostgresURLRepository][Create]Error inserting URL: %w", err)
		}

	}
	return shortCode, nil
}

func (r *PostgresURLRepository) GetByCode(ctx context.Context, shortCode string) (urls.URL, error) {
	query := `SELECT shortcode, long_url, created_at, updated_at, user_id, last_clicked_at, active FROM urls WHERE shortcode = $1`
	readReplicaDB := r.dbProvider.GetReadReplica()

	dbCtx, cancel := context.WithTimeout(ctx, r.dbProvider.GetQueryTimeout())
	defer cancel()

	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		metrics.ObserveDBQuery(
			"get_by_short_code",
			duration,
		)
	}()
	var url urls.URL
	err := readReplicaDB.GetContext(dbCtx, &url, query, shortCode)
	if err != nil {
		logger.Logger.Errorf("[PostgresURLRepository][GetByCode]Error fetching URL: %v", err)
		metrics.ObserveDBQueryError("get_by_short_code", err)
		if errors.Is(err, sql.ErrNoRows) {
			return urls.URL{}, apperr.NotFound("urls", urls.CodeNotFound, "URL not found", map[string]string{"shortcode": shortCode}, err)
		}
		return urls.URL{}, err
	}
	return url, nil
}

func (r *PostgresURLRepository) UpdateLongURL(ctx context.Context, shortCode string, newLongURL string, userID int64) error {
	query := `UPDATE urls SET long_url = $1, updated_at = NOW() WHERE shortcode = $2 AND user_id = $3`
	masterDB := r.dbProvider.GetMaster()

	dbCtx, cancel := context.WithTimeout(ctx, r.dbProvider.GetQueryTimeout())
	defer cancel()

	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		metrics.ObserveDBQuery(
			"update_long_url",
			duration,
		)
	}()
	_, err := masterDB.ExecContext(dbCtx, query, newLongURL, shortCode)
	if err != nil {
		logger.Logger.Errorf("[PostgresURLRepository][UpdateLongURL]Error updating URL: %v", err)
		metrics.ObserveDBQueryError("update_long_url", err)
		return err
	}
	return nil
}

func (r *PostgresURLRepository) DeleteURL(ctx context.Context, shortCode string, userID int64) error {
	query := `DELETE FROM urls WHERE shortcode = $1`
	masterDB := r.dbProvider.GetMaster()

	dbCtx, cancel := context.WithTimeout(ctx, r.dbProvider.GetQueryTimeout())
	defer cancel()

	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		metrics.ObserveDBQuery(
			"delete_url",
			duration,
		)
	}()
	_, err := masterDB.ExecContext(dbCtx, query, shortCode)
	if err != nil {
		logger.Logger.Errorf("[PostgresURLRepository][DeleteURL]Error deleting URL: %v", err)
		metrics.ObserveDBQueryError("delete_url", err)
		return err
	}
	return nil
}

func (r *PostgresURLRepository) ListByUserID(ctx context.Context, userID int64) ([]urls.URL, error) {
	query := `SELECT shortcode, long_url, created_at, updated_at, user_id, last_clicked_at, active FROM urls WHERE user_id = $1`
	readReplicaDB := r.dbProvider.GetReadReplica()

	dbCtx, cancel := context.WithTimeout(ctx, r.dbProvider.GetQueryTimeout())
	defer cancel()

	start := time.Now()
	defer func() {
		duration := time.Since(start).Seconds()
		metrics.ObserveDBQuery(
			"list_by_user_id",
			duration,
		)
	}()
	var urls []urls.URL
	err := readReplicaDB.SelectContext(dbCtx, &urls, query, userID)
	if err != nil {
		logger.Logger.Errorf("[PostgresURLRepository][ListByUserID]Error fetching URLs: %v", err)
		metrics.ObserveDBQueryError("list_by_user_id", err)
		return nil, err
	}
	return urls, nil
}
