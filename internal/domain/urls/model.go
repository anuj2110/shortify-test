package urls

import "time"

type URL struct {
	ShortCode  string `json:"short_code" db:"shortcode"`
	LongURL    string `json:"long_url" db:"long_url"`
	CreatedAt time.Time	`json:"created_at" db:"created_at"`
	UpdatedAt time.Time	`json:"updated_at" db:"updated_at"`
	UserID   *int64  `json:"user_id" db:"user_id"`
	LastClikckedAt *time.Time `json:"last_clicked_at" db:"last_clicked_at"`
	Active bool `json:"active" db:"active"`
}