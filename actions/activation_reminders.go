package actions

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"time"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/urls"

	"app/models"
)

const (
	MaxActivationReminders = 3
	ActivationReminderGap  = 24 * time.Hour
	MaxRemindersPerBatch   = 100
)

// ReminderResult counts the reminders sent and the accounts refused, by reason: already_activated, deleted,
// blocked (also a suspended user), limit_reached, too_soon.
type ReminderResult struct {
	Sent    int
	Refused map[string]int
}

// SendActivationReminders sends the verification email again to each account that is not activated yet, within
// the limits above, and records a reminder and an audit row, carrying the admin's reason, for each. An account that is refused never stops
// the others. At most MaxRemindersPerBatch of ids are handled.
func SendActivationReminders(ctx context.Context, subjectType string, ids []int64, reason string, by models.AdminActor) (ReminderResult, error) {
	result := ReminderResult{Refused: map[string]int{}}
	if subjectType != models.ReminderUser && subjectType != models.ReminderVendor {
		return result, fmt.Errorf("activation reminders for %q are not supported", subjectType)
	}
	if len(ids) > MaxRemindersPerBatch {
		ids = ids[:MaxRemindersPerBatch]
	}
	if len(ids) == 0 {
		return result, nil
	}

	if subjectType == models.ReminderVendor {
		return sendVendorReminders(ctx, ids, reason, by)
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		result = ReminderResult{Refused: map[string]int{}}

		users, err := model.Query[models.User]().WhereIn("id", ids).OrderBy("created_at").OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}

		userIDs := make([]int64, len(users))
		for i, user := range users {
			userIDs[i] = user.ID
		}
		summaries, err := models.ReminderSummaries(ctx, models.ReminderUser, userIDs)
		if err != nil {
			return err
		}

		now := date.Now(ctx)
		for _, user := range users {
			summary := summaries[user.ID]

			switch {
			case user.DeletedAt != nil:
				result.Refused["deleted"]++
			case user.EmailVerifiedAt != nil:
				result.Refused["already_activated"]++
			case user.BlockedAt != nil || user.SuspendedAt != nil:
				result.Refused["blocked"]++
			case summary.Count >= MaxActivationReminders:
				result.Refused["limit_reached"]++
			case summary.LastAt != nil && now.Sub(*summary.LastAt) < ActivationReminderGap:
				result.Refused["too_soon"]++
			default:
				if err := sendVerificationLink(ctx, &user); err != nil {
					return err
				}

				err := db.Table("activation_reminders").Insert(ctx, db.Values{
					"subject_type": models.ReminderUser,
					"subject_id":   user.ID,
					"admin_id":     by.AdminID,
					"created_at":   now,
				})
				if err != nil {
					return err
				}

				err = by.Audit(ctx, models.AuditEntry{
					Action:      "user.activation_reminder_sent",
					SubjectType: "user",
					SubjectID:   &user.ID,
					Reason:      &reason,
					Changes:     map[string]any{"count": summary.Count + 1},
				})
				if err != nil {
					return err
				}

				result.Sent++
			}
		}

		return nil
	})

	return result, err
}

// sendVerificationLink queues the framework's verification email with a fresh link. laravelauth.SendVerificationLink
// needs a request, and an action has only a context, so this builds the same signed link and mailable.
func sendVerificationLink(ctx context.Context, user *models.User) error {
	sum := sha1.Sum([]byte(user.EmailForVerification()))

	link, err := urls.TemporarySignedRoute(ctx, "verification.verify", time.Hour,
		"id", user.AuthIdentifier(), "hash", hex.EncodeToString(sum[:]))
	if err != nil {
		return err
	}

	return mail.To(user).Queue(ctx, laravelauth.VerificationEmail{URL: link})
}

// sendVendorReminders is SendActivationReminders for vendors. A vendor is activated when its business email is
// verified, whatever its status; a closed vendor (its owner deleted the account) is refused as deleted.
func sendVendorReminders(ctx context.Context, ids []int64, reason string, by models.AdminActor) (ReminderResult, error) {
	result := ReminderResult{Refused: map[string]int{}}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		result = ReminderResult{Refused: map[string]int{}}

		vendors, err := model.Query[models.Vendor]().WhereIn("id", ids).OrderBy("created_at").OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return err
		}

		vendorIDs := make([]int64, len(vendors))
		for i, vendor := range vendors {
			vendorIDs[i] = vendor.ID
		}
		summaries, err := models.ReminderSummaries(ctx, models.ReminderVendor, vendorIDs)
		if err != nil {
			return err
		}

		now := date.Now(ctx)
		for _, vendor := range vendors {
			summary := summaries[vendor.ID]

			switch {
			case vendor.DeletedAt != nil:
				result.Refused["deleted"]++
			case vendor.EmailVerifiedAt != nil:
				result.Refused["already_activated"]++
			case summary.Count >= MaxActivationReminders:
				result.Refused["limit_reached"]++
			case summary.LastAt != nil && now.Sub(*summary.LastAt) < ActivationReminderGap:
				result.Refused["too_soon"]++
			default:
				if err := SendVendorVerification(ctx, &vendor); err != nil {
					return err
				}

				err := db.Table("activation_reminders").Insert(ctx, db.Values{
					"subject_type": models.ReminderVendor,
					"subject_id":   vendor.ID,
					"admin_id":     by.AdminID,
					"created_at":   now,
				})
				if err != nil {
					return err
				}

				err = by.Audit(ctx, models.AuditEntry{
					Action:      "vendor.activation_reminder_sent",
					SubjectType: "vendor",
					SubjectID:   &vendor.ID,
					CountryID:   &vendor.CountryID,
					Reason:      &reason,
					Changes:     map[string]any{"count": summary.Count + 1},
				})
				if err != nil {
					return err
				}

				result.Sent++
			}
		}

		return nil
	})

	return result, err
}
