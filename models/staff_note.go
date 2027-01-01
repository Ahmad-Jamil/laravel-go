package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

const (
	NoteOnUser   = "user"
	NoteOnVendor = "vendor"
	// MaxNoteLength is the most characters a staff note may have.
	MaxNoteLength = 2000
)

// StaffNote is one admin's note on a user or a vendor, with the admin's name.
type StaffNote struct {
	ID        int64     `json:"id"`
	Author    string    `json:"author"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
}

// StaffNotesFor are the notes on the subject, newest first. It is never nil.
func StaffNotesFor(ctx context.Context, subjectType string, subjectID int64) ([]StaffNote, error) {
	notes, err := db.Table("staff_notes").
		Join("admins", "admins.id", "=", "staff_notes.admin_id").
		Select("staff_notes.id", "staff_notes.body", "staff_notes.created_at").
		SelectRaw("admins.name as author").
		WhereEq("staff_notes.subject_type", subjectType).
		WhereEq("staff_notes.subject_id", subjectID).
		OrderByDesc("staff_notes.created_at").
		OrderByDesc("staff_notes.id").
		Get[StaffNote](ctx)
	if notes == nil {
		notes = []StaffNote{}
	}

	return notes, err
}
