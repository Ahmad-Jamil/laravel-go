package admin

import (
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

// ReasonForm is what every state-changing admin action posts: why.
type ReasonForm struct {
	Reason string `json:"reason"`
}

func (f *ReasonForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.Min(10), rule.Max(1000)),
	)
}

// Reason reads "reason" from the request body of an admin action and returns it, trimmed. A missing or short
// reason comes back as a validation error on "reason", and the caller must stop before changing anything.
func Reason(r *web.Request) (string, error) {
	form, err := r.Validate[ReasonForm]()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(form.Reason), nil
}
