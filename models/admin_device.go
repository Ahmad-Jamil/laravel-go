package models

import "time"

// AdminDevice is a browser an admin proved with a texted code. TokenHash is the SHA-256 of the cookie's value.
type AdminDevice struct {
	ID         int64     `json:"id"`
	AdminID    int64     `json:"admin_id"`
	TokenHash  string    `json:"-"`
	UserAgent  *string   `json:"-"`
	IP         *string   `json:"-" db:"ip"`
	LastUsedAt time.Time `json:"last_used_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}
