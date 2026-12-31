package actions

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/models"
)

// ErrNoteLength means the note is blank or longer than models.MaxNoteLength.
var ErrNoteLength = errors.New("a note needs between 1 and 2000 characters")

// AddStaffNote appends the admin's note to a user or a vendor and audits it. Notes are never changed or removed.
func AddStaffNote(ctx context.Context, subjectType string, subjectID int64, body string, by models.AdminActor) error {
	body = strings.TrimSpace(body)
	if body == "" || utf8.RuneCountInString(body) > models.MaxNoteLength {
		return ErrNoteLength
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		id, err := db.Table("staff_notes").InsertGetID(ctx, db.Values{
			"subject_type": subjectType,
			"subject_id":   subjectID,
			"admin_id":     by.AdminID,
			"body":         body,
			"created_at":   date.Now(ctx),
		})
		if err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{
			Action: "note.added", SubjectType: subjectType, SubjectID: &subjectID, Changes: map[string]any{"note_id": id},
		})
	})
}
