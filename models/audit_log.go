package models

import (
	"context"
	"encoding/json"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

const (
	AuditActorAdmin  = "admin"
	AuditActorUser   = "user"
	AuditActorSystem = "system"
	AuditActorCLI    = "cli"
)

// AuditEntry is one thing somebody did. Empty SubjectType, IP and UserAgent are stored as NULL.
type AuditEntry struct {
	ActorType   string
	ActorID     *int64
	Action      string
	SubjectType string
	SubjectID   *int64
	CountryID   *int64
	Reason      *string
	Changes     map[string]any
	IP          string
	UserAgent   string
}

// Audit appends the entry to the audit log.
func Audit(ctx context.Context, entry AuditEntry) error {
	var changes *string
	if entry.Changes != nil {
		encoded, err := json.Marshal(entry.Changes)
		if err != nil {
			return err
		}
		changes = new(string(encoded))
	}

	return db.Table("audit_logs").Insert(ctx, db.Values{
		"created_at":   date.Now(ctx),
		"actor_type":   entry.ActorType,
		"actor_id":     entry.ActorID,
		"action":       entry.Action,
		"subject_type": nullIfEmpty(entry.SubjectType),
		"subject_id":   entry.SubjectID,
		"country_id":   entry.CountryID,
		"reason":       entry.Reason,
		"changes":      changes,
		"ip":           nullIfEmpty(entry.IP),
		"user_agent":   nullIfEmpty(truncate(entry.UserAgent, 512)),
	})
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

func truncate(s string, max int) string {
	if runes := []rune(s); len(runes) > max {
		return string(runes[:max])
	}

	return s
}

// AdminActor is the logged-in admin doing something, with where they do it from.
type AdminActor struct {
	AdminID   int64
	IP        string
	UserAgent string
}

// Audit writes the entry as done by the admin.
func (a AdminActor) Audit(ctx context.Context, entry AuditEntry) error {
	entry.ActorType = AuditActorAdmin
	entry.ActorID = &a.AdminID
	entry.IP = a.IP
	entry.UserAgent = a.UserAgent

	return Audit(ctx, entry)
}
