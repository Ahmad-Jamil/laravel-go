package actions

import (
	"context"
	"log/slog"

	"go.laravel.com/config"
	"go.laravel.com/sms"
)

// SMSProviderReady reports whether texts can really be delivered: a Telnyx sender with
// its key and a number or messaging profile to send from, or a named sender with a key.
// The default "log" sender only writes to the log, so it does not count.
func SMSProviderReady(ctx context.Context) bool {
	cfg := config.From(ctx).SMS

	if cfg.Sender == "telnyx" {
		return cfg.Telnyx.Key != "" && (cfg.Telnyx.From != "" || cfg.From != "" || cfg.Telnyx.MessagingProfileID != "")
	}

	named, ok := cfg.Senders[cfg.Sender]

	return ok && named.Key != ""
}

// SendSMS queues a text to an international number. While no SMS provider is set up it
// sends nothing, only logs what it would have sent, and still returns true, so a missing
// provider never counts as a failure. It returns false only when a ready provider's
// queue refused the text, which is logged.
func SendSMS(ctx context.Context, number, text string) bool {
	if !SMSProviderReady(ctx) {
		slog.InfoContext(ctx, "SMS not sent: no SMS provider is set up", "to", number, "text", text)

		return true
	}

	if err := sms.To(number).Queue(ctx, text); err != nil {
		slog.ErrorContext(ctx, "SMS not queued", "to", number, "error", err)

		return false
	}

	return true
}
