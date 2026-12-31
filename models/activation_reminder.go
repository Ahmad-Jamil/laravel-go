package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

// The kinds of account an activation reminder goes to.
const (
	ReminderUser   = "user"
	ReminderVendor = "vendor"
)

// ReminderSummary is how many reminders an account has had and when the last one was sent.
type ReminderSummary struct {
	Count  int        `json:"count"`
	LastAt *time.Time `json:"last_at"`
}

type reminderRow struct {
	SubjectID int64     `db:"subject_id"`
	CreatedAt time.Time `db:"created_at"`
}

// ReminderSummaries reads the summaries of the accounts with at least one reminder; the others are absent.
func ReminderSummaries(ctx context.Context, subjectType string, ids []int64) (map[int64]ReminderSummary, error) {
	summaries := map[int64]ReminderSummary{}
	if len(ids) == 0 {
		return summaries, nil
	}

	rows, err := db.Table("activation_reminders").
		Select("subject_id", "created_at").
		WhereEq("subject_type", subjectType).
		WhereIn("subject_id", ids).
		Get[reminderRow](ctx)
	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		summary := summaries[row.SubjectID]
		summary.Count++
		if summary.LastAt == nil || row.CreatedAt.After(*summary.LastAt) {
			last := row.CreatedAt
			summary.LastAt = &last
		}
		summaries[row.SubjectID] = summary
	}

	return summaries, nil
}
