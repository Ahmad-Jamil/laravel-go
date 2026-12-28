package models

import (
	"fmt"
	"time"

	"go.laravel.com/model"
)

const (
	ExportPending = "pending"
	ExportReady   = "ready"
	ExportFailed  = "failed"

	// ExportLifetime is how long a finished export can be downloaded before the file is deleted.
	ExportLifetime = 24 * time.Hour

	// ExportDisk is the private disk the files are kept on: they are never served by address.
	ExportDisk = "local"
)

// DataExport is one request by a user for a copy of their own data.
type DataExport struct {
	model.Model

	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Status    string    `json:"status" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// ExportPath is where an export's file is kept on ExportDisk.
func ExportPath(id int64) string {
	return fmt.Sprintf("exports/%d.json", id)
}

// Expired reports whether the download time has run out, counted from when the file was ready.
func (e DataExport) Expired(now time.Time) bool {
	return now.After(e.UpdatedAt.Add(ExportLifetime))
}
