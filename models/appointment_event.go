package models

import (
	"context"
	"time"

	"go.laravel.com/model"
)

const (
	ActorUser   = "user"
	ActorVendor = "vendor"
	ActorSystem = "system"
	ActorAdmin  = "admin"

	EventBooked      = "booked"
	EventRescheduled = "rescheduled"
	EventCancelled   = "cancelled"
	EventCompleted   = "completed"
	EventNoShow      = "no_show"
	EventReminded    = "reminded"
	EventRequested   = "requested"
	EventAccepted    = "accepted"
	EventDeclined    = "declined"
	EventExpired     = "expired"
)

// AppointmentEvent is one thing that happened to an appointment. Times are UTC.
type AppointmentEvent struct {
	model.Model

	ID            int64      `json:"-"`
	AppointmentID int64      `json:"-"`
	Actor         string     `json:"actor"`
	Action        string     `json:"action"`
	OldStartsAt   *time.Time `json:"old_starts_at"`
	NewStartsAt   *time.Time `json:"new_starts_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

// RecordEvent adds to an appointment's history.
func RecordEvent(ctx context.Context, appointmentID int64, actor, action string, oldStartsAt, newStartsAt *time.Time) error {
	event := AppointmentEvent{
		AppointmentID: appointmentID, Actor: actor, Action: action,
		OldStartsAt: oldStartsAt, NewStartsAt: newStartsAt,
	}

	return model.Create(ctx, &event)
}

// AppointmentHistory is what happened to an appointment, oldest first.
func AppointmentHistory(ctx context.Context, appointmentID int64) ([]AppointmentEvent, error) {
	return model.Query[AppointmentEvent]().WhereEq("appointment_id", appointmentID).OrderBy("id").Get(ctx)
}
