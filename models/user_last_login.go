package models

import "time"

type UserLastLogin struct {
	ID            int64     `json:"id"`
	UserID        int64     `json:"user_id"`
	LastLoginAt   time.Time `json:"last_login_at"`
	LoginPlatform string    `json:"login_platform"`
	IPAddress     *string   `json:"ip_address"`
	UserAgent     *string   `json:"user_agent"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (UserLastLogin) TableName() string {
    return "user_last_login"
}