package actions

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"math"
	"slices"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/lang"
	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/sms"
	"go.laravel.com/urls"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

const (
	// InvitationWindow is how long an admin has to open the setup link.
	InvitationWindow = 48 * time.Hour
	// MaxAdminFailures wrong passwords or codes in a row lock the admin out for AdminLockout.
	MaxAdminFailures = 10
	AdminLockout     = 15 * time.Minute
)

var (
	ErrAdminEmailTaken  = errors.New("an admin with this email already exists")
	ErrAdminPhoneTaken  = errors.New("an admin with this phone already exists")
	ErrAdminCredentials = errors.New("These credentials do not match our records.")
	ErrAdminCode        = errors.New("The code is not valid.")
	ErrAdminNoPhone     = errors.New("This admin has no phone to text a code to.")
	ErrLastSuperAdmin   = errors.New("There must always be at least one active super admin.")
	ErrAlreadySetUp     = errors.New("This admin has already set up their account.")
	ErrSuperAdminTarget = errors.New("Only a super admin can change a super admin.")
)

// ErrAdminLocked is returned while too many failed logins keep the admin out.
type ErrAdminLocked struct{ Until time.Time }

func (ErrAdminLocked) Error() string {
	return "Too many failed attempts. Try again in :minutes minutes."
}

// Minutes is how many minutes are left at now, rounded up.
func (e ErrAdminLocked) Minutes(now time.Time) int {
	return max(1, int(math.Ceil(e.Until.Sub(now).Minutes())))
}

type NewAdmin struct {
	Name      string
	Email     string
	Phone     string // E.164, already normalised (NormalizePhone)
	CountryID int64
	InvitedBy *int64
}

var errInvalidPhone = errors.New("invalid phone")

// NormalizePhone joins what the admin typed with the country's phone extension and returns the E.164 number.
// A number that starts with "+" is used as it is. Otherwise one leading zero is dropped, as in 050 123 4567.
// Spaces, dots, hyphens and parentheses are ignored. The result has 8 to 15 digits.
func NormalizePhone(country models.Country, raw string) (string, error) {
	typed := strings.TrimSpace(raw)
	if !strings.HasPrefix(typed, "+") {
		typed = country.PhoneExtension + strings.TrimPrefix(stripPhoneMarks(typed), "0")
	}

	number, err := sms.Normalize(typed)
	if err != nil || len(number) < 9 {
		return "", errInvalidPhone
	}

	return number, nil
}

func stripPhoneMarks(s string) string {
	return strings.Map(func(r rune) rune {
		if strings.ContainsRune(" -.()", r) {
			return -1
		}

		return r
	}, s)
}

// phoneFor normalises the phone for a form, with a field error on "phone" when it is not a number.
func phoneFor(ctx context.Context, country models.Country, raw string) (string, error) {
	number, err := NormalizePhone(country, raw)
	if err != nil {
		return "", fieldError(ctx, "phone", "Enter a valid phone number.")
	}

	return number, nil
}

// CreateAdmin stores the admin with a fresh invitation and returns the plain token, which is never stored.
// The email is lower-cased.
func CreateAdmin(ctx context.Context, input NewAdmin) (models.Admin, string, error) {
	token, err := newInvitationToken()
	if err != nil {
		return models.Admin{}, "", err
	}

	now := date.Now(ctx)
	admin := models.Admin{
		Name:                input.Name,
		Email:               strings.ToLower(input.Email),
		Phone:               nullIfEmpty(input.Phone),
		CountryID:           input.CountryID,
		InvitedBy:           input.InvitedBy,
		InvitationTokenHash: new(InvitationTokenHash(token)),
		InvitationExpiresAt: new(now.Add(InvitationWindow)),
	}

	if err := model.Create(ctx, &admin); err != nil {
		if db.IsUniqueViolation(err) {
			if input.Phone != "" {
				if taken, err := model.Query[models.Admin]().WhereEq("phone", input.Phone).Exists(ctx); err == nil && taken {
					return models.Admin{}, "", ErrAdminPhoneTaken
				}
			}

			return models.Admin{}, "", ErrAdminEmailTaken
		}

		return models.Admin{}, "", err
	}

	return admin, token, nil
}

func newInvitationToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(raw), nil
}

// InvitationTokenHash is how an invitation token is stored: SHA-256 as hex.
func InvitationTokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))

	return hex.EncodeToString(sum[:])
}

// FindInvitation returns the admin whose unexpired invitation matches token, or db not-found.
func FindInvitation(ctx context.Context, token string) (models.Admin, error) {
	return model.Query[models.Admin]().
		WhereEq("invitation_token_hash", InvitationTokenHash(token)).
		WhereGt("invitation_expires_at", date.Now(ctx)).
		WhereNull("password").
		First(ctx)
}

// AcceptInvitation saves the password hash and clears the invitation, which finishes the setup.
func AcceptInvitation(ctx context.Context, admin *models.Admin, password string) error {
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	if admin.InvitationTokenHash == nil {
		return &db.NotFoundError{Table: "admins"}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		// The conditions make the update the single use of the link, even when two requests race.
		updated, err := model.Query[models.Admin]().
			WhereEq("id", admin.ID).
			WhereEq("invitation_token_hash", *admin.InvitationTokenHash).
			WhereGt("invitation_expires_at", date.Now(ctx)).
			WhereNull("password").
			Update(ctx, db.Values{
				"password":              hashed,
				"invitation_token_hash": nil,
				"invitation_expires_at": nil,
			})
		if err != nil {
			return err
		}
		if updated == 0 {
			return &db.NotFoundError{Table: "admins"}
		}
		admin.Password = &hashed
		admin.InvitationTokenHash, admin.InvitationExpiresAt = nil, nil

		return models.Audit(ctx, models.AuditEntry{
			ActorType:   models.AuditActorAdmin,
			ActorID:     &admin.ID,
			Action:      "admin.invitation_accepted",
			SubjectType: "admin",
			SubjectID:   &admin.ID,
			CountryID:   &admin.CountryID,
		})
	})
}

// CheckAdminPassword finds the admin by lower-cased email and checks the password. A missing admin, an admin who
// cannot log in, or a wrong password give ErrAdminCredentials. A wrong password counts a failure (RecordAdminFailure).
// A locked admin gives ErrAdminLocked, even with the right password.
func CheckAdminPassword(ctx context.Context, email, password string) (*models.Admin, error) {
	admin, err := model.Query[models.Admin]().WhereEq("email", strings.ToLower(email)).First(ctx)
	if err != nil && !db.IsNotFound(err) {
		return nil, err
	}

	now := date.Now(ctx)
	if admin.CanLogIn(now) && admin.LockedAt(now) {
		return nil, ErrAdminLocked{Until: *admin.LockedUntil}
	}

	// CheckLogin does the work of a real check for a missing hash, so the time taken doesn't tell whether the
	// email belongs to an admin.
	if !hash.From(ctx).CheckLogin(password, admin.AuthPassword()) {
		if admin.ID != 0 && admin.CanLogIn(now) {
			if err := RecordAdminFailure(ctx, &admin); err != nil {
				return nil, err
			}
		}

		return nil, ErrAdminCredentials
	}
	if !admin.CanLogIn(now) {
		return nil, ErrAdminCredentials
	}

	return &admin, nil
}

// CheckAdminCode accepts the code last emailed to the admin (SendAdminCode) while it is unexpired, and uses it up.
// A wrong or expired code counts a failure and gives ErrAdminCode. A locked admin gives ErrAdminLocked, and one who
// can no longer log in ErrAdminCredentials. The admin is reloaded, so a lock-out or deactivation since the password
// step counts.
func CheckAdminCode(ctx context.Context, admin *models.Admin, code string) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// The row lock makes the code single-use even when two requests send it at once.
		fresh, err := model.Query[models.Admin]().WhereEq("id", admin.ID).LockForUpdate().First(ctx)
		if db.IsNotFound(err) {
			return ErrAdminCredentials
		}
		if err != nil {
			return err
		}
		*admin = fresh

		now := date.Now(ctx)
		if admin.LockedAt(now) {
			return ErrAdminLocked{Until: *admin.LockedUntil}
		}
		if !admin.CanLogIn(now) {
			return ErrAdminCredentials
		}
		matches, err := matchesAdminCode(ctx, *admin, code, now)
		if err != nil {
			return err
		}
		if !matches {
			return ErrAdminCode
		}

		_, err = model.Query[models.Admin]().WhereEq("id", admin.ID).
			Update(ctx, db.Values{"email_code_hash": nil, "email_code_expires_at": nil})
		admin.EmailCodeHash, admin.EmailCodeExpiresAt = nil, nil

		return err
	})
	if errors.Is(err, ErrAdminCode) {
		if err := RecordAdminFailure(ctx, admin); err != nil {
			return err
		}
	}

	return err
}

// RecordAdminFailure adds one failure; at MaxAdminFailures it sets locked_until = now + AdminLockout, resets the
// count, and writes admin.locked. The admin's FailedLogins and LockedUntil are updated to match.
func RecordAdminFailure(ctx context.Context, admin *models.Admin) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		query := model.Query[models.Admin]().WhereEq("id", admin.ID)
		if _, err := query.Increment(ctx, "failed_logins", 1); err != nil {
			return err
		}

		// Only the request that reaches the limit matches, so concurrent failures lock the admin once.
		until := date.Now(ctx).Add(AdminLockout)
		locked, err := model.Query[models.Admin]().
			WhereEq("id", admin.ID).
			WhereGe("failed_logins", MaxAdminFailures).
			Update(ctx, db.Values{"failed_logins": 0, "locked_until": until})
		if err != nil {
			return err
		}
		if locked == 0 {
			admin.FailedLogins++

			return nil
		}

		admin.FailedLogins = 0
		admin.LockedUntil = &until

		err = models.Audit(ctx, models.AuditEntry{
			ActorType:   models.AuditActorSystem,
			Action:      "admin.locked",
			SubjectType: "admin",
			SubjectID:   &admin.ID,
			CountryID:   &admin.CountryID,
			Changes:     map[string]any{"locked_until": until.UTC().Format(time.RFC3339)},
		})
		if err != nil {
			return err
		}

		return alertSuperAdmins(ctx, *admin)
	})
}

// RecordAdminLogin resets failed_logins, sets last_login_at and last_login_ip.
func RecordAdminLogin(ctx context.Context, admin *models.Admin, ip string) error {
	now := date.Now(ctx)
	_, err := model.Query[models.Admin]().WhereEq("id", admin.ID).Update(ctx, db.Values{
		"failed_logins": 0,
		"last_login_at": now,
		"last_login_ip": nullIfEmpty(ip),
	})
	if err != nil {
		return err
	}

	admin.FailedLogins = 0
	admin.LastLoginAt = &now
	admin.LastLoginIP = nullIfEmpty(ip)

	return nil
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

// sessionsEnd is the first instant after the current second: sessions are stamped in whole seconds, so
// every session that exists now logged in before it.
func sessionsEnd(ctx context.Context) time.Time {
	return date.Now(ctx).Truncate(time.Second).Add(time.Second)
}

// RevokeAdminSessions refuses every session of the admin that logged in before at, and forgets their trusted
// devices, so the next login on any browser asks for a texted code.
func RevokeAdminSessions(ctx context.Context, admin *models.Admin, at time.Time) error {
	_, err := model.Query[models.Admin]().WhereEq("id", admin.ID).Update(ctx, db.Values{"sessions_revoked_at": at})
	if err != nil {
		return err
	}

	admin.SessionsRevokedAt = &at

	return RevokeAdminDevices(ctx, admin)
}

type InviteAdmin struct {
	Name      string
	Email     string
	Phone     string // as typed: the country's extension is added when it has no "+"
	CountryID int64
	RoleIDs   []int64
}

// InviteAdminByEmail creates the admin with the roles and sends the setup link. The actor must be allowed to
// give every role.
func InviteAdminByEmail(ctx context.Context, input InviteAdmin, actor models.Admin, by models.AdminActor, reason string) (models.Admin, error) {
	var invited models.Admin

	err := db.Transaction(ctx, func(ctx context.Context) error {
		country, err := supportedCountry(ctx, input.CountryID)
		if err != nil {
			return err
		}

		phone, err := phoneFor(ctx, country, input.Phone)
		if err != nil {
			return err
		}

		granter, err := models.LoadPermissions(ctx, actor.ID)
		if err != nil {
			return err
		}
		roles, err := grantableRoles(ctx, granter, input.RoleIDs)
		if err != nil {
			return err
		}

		admin, token, err := CreateAdmin(ctx, NewAdmin{
			Name: input.Name, Email: input.Email, Phone: phone, CountryID: country.ID, InvitedBy: &actor.ID,
		})
		if errors.Is(err, ErrAdminEmailTaken) {
			return fieldError(ctx, "email", "This email already belongs to an admin.")
		}
		if errors.Is(err, ErrAdminPhoneTaken) {
			return fieldError(ctx, "phone", "This phone already belongs to an admin.")
		}
		if err != nil {
			return err
		}

		names := make([]string, len(roles))
		for i, role := range roles {
			if err := models.AssignRole(ctx, admin.ID, role.ID, &actor.ID); err != nil {
				return err
			}
			names[i] = role.Name
		}

		if err := sendAdminInvitation(ctx, admin, token, actor.Name); err != nil {
			return err
		}

		invited = admin

		return by.Audit(ctx, models.AuditEntry{
			Action:      "admin.invited",
			SubjectType: "admin",
			SubjectID:   &admin.ID,
			CountryID:   &admin.CountryID,
			Reason:      nullable(reason),
			Changes:     map[string]any{"roles": names, "country": country.CountryCode, "phone": admin.MaskedPhone()},
		})
	})
	if err != nil {
		return models.Admin{}, err
	}

	return invited, nil
}

// ResendInvitation replaces the setup link of an admin who has not finished setting up. The old link stops working.
func ResendInvitation(ctx context.Context, admin *models.Admin, by models.AdminActor, reason string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		fresh, err := model.Query[models.Admin]().WhereEq("id", admin.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if fresh.Password != nil {
			return ErrAlreadySetUp
		}

		token, err := issueToken(ctx, &fresh, InvitationWindow)
		if err != nil {
			return err
		}
		*admin = fresh

		if err := sendAdminInvitation(ctx, fresh, token, inviterName(ctx, by)); err != nil {
			return err
		}

		return by.Audit(ctx, models.AuditEntry{
			Action: "admin.invitation_resent", SubjectType: "admin", SubjectID: &admin.ID, CountryID: &admin.CountryID,
			Reason: nullable(reason),
		})
	})
}

type AdminChanges struct {
	CountryID int64
	// Phone is as typed. Empty keeps the phone the admin has.
	Phone   string
	RoleIDs []int64
}

// UpdateAdmin sets the admin's country, phone and roles. Only a super admin may change an admin who holds a super
// admin role (ErrSuperAdminTarget). Both the roles that are added and the ones removed must be
// roles the actor could build themselves, so nobody strips power they could not give.
func UpdateAdmin(ctx context.Context, target *models.Admin, changes AdminChanges, actor models.Admin, by models.AdminActor, reason string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// Locking the super admins first, in every action, keeps two of them from removing each other.
		supers, err := lockActiveSuperAdmins(ctx)
		if err != nil {
			return err
		}

		current, err := model.Query[models.Admin]().WhereEq("id", target.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}

		granter, err := models.LoadPermissions(ctx, actor.ID)
		if err != nil {
			return err
		}

		newCountry, err := supportedCountryChange(ctx, current.CountryID, changes.CountryID)
		if err != nil {
			return err
		}

		held, err := db.Table("admin_roles").WhereEq("admin_id", current.ID).Pluck[int64](ctx, "role_id")
		if err != nil {
			return err
		}
		heldRoles, err := loadRoles(ctx, held)
		if err != nil {
			return err
		}
		// Changing a super admin's phone or country would let a lesser admin take over their login.
		protected := !granter.IsSuperAdmin() && slices.ContainsFunc(heldRoles, func(role models.Role) bool { return isSuperAdminRole(&role) })
		wanted := slices.Compact(slices.Sorted(slices.Values(changes.RoleIDs)))
		added := idsMissingFrom(wanted, held)
		removed := idsMissingFrom(held, wanted)

		addedRoles, err := loadRoles(ctx, added)
		if err != nil {
			return err
		}
		removedRoles, err := loadRoles(ctx, removed)
		if err != nil {
			return err
		}
		if err := grantableRolesExist(ctx, wanted); err != nil {
			return err
		}

		// The last super admin stays whoever asks, so this comes before the grant rules.
		for _, role := range removedRoles {
			if isSuperAdminRole(&role) && slices.Contains(supers, current.ID) && len(supers) <= 1 {
				return ErrLastSuperAdmin
			}
		}
		if err := checkGrantableRoles(ctx, granter, addedRoles); err != nil {
			return err
		}
		if err := checkGrantableRoles(ctx, granter, removedRoles); err != nil {
			return err
		}
		if protected && (newCountry != nil || len(added)+len(removed) > 0) {
			return ErrSuperAdminTarget
		}

		entry := func(action string, changes map[string]any) models.AuditEntry {
			return models.AuditEntry{
				Action: action, SubjectType: "admin", SubjectID: &current.ID, CountryID: &current.CountryID,
				Reason: nullable(reason), Changes: changes,
			}
		}

		for _, role := range removedRoles {
			if _, err := db.Table("admin_roles").WhereEq("admin_id", current.ID).WhereEq("role_id", role.ID).Delete(ctx); err != nil {
				return err
			}
			if err := by.Audit(ctx, entry("admin.role_removed", map[string]any{"role": role.Name})); err != nil {
				return err
			}
		}
		for _, role := range addedRoles {
			if err := models.AssignRole(ctx, current.ID, role.ID, &actor.ID); err != nil {
				return err
			}
			if err := by.Audit(ctx, entry("admin.role_assigned", map[string]any{"role": role.Name})); err != nil {
				return err
			}
		}

		if newCountry != nil {
			previous, err := model.Find[models.Country](ctx, current.CountryID)
			if err != nil {
				return err
			}
			if _, err := model.Query[models.Admin]().WhereEq("id", current.ID).Update(ctx, db.Values{"country_id": newCountry.ID}); err != nil {
				return err
			}
			if err := by.Audit(ctx, entry("admin.country_changed", map[string]any{
				"country": []string{previous.CountryCode, newCountry.CountryCode},
			})); err != nil {
				return err
			}
			target.CountryID = newCountry.ID
		}

		if strings.TrimSpace(changes.Phone) == "" {
			return nil
		}
		country, err := model.Find[models.Country](ctx, target.CountryID)
		if err != nil {
			return err
		}
		number, err := phoneFor(ctx, country, changes.Phone)
		if err != nil {
			return err
		}
		if current.Phone != nil && *current.Phone == number {
			return nil
		}
		if protected {
			return ErrSuperAdminTarget
		}

		if _, err := model.Query[models.Admin]().WhereEq("id", current.ID).Update(ctx, db.Values{"phone": number}); err != nil {
			if db.IsUniqueViolation(err) {
				return fieldError(ctx, "phone", "This phone already belongs to an admin.")
			}

			return err
		}
		before := current.MaskedPhone()
		current.Phone = &number
		target.Phone = &number

		// A new number is a new second factor: sessions and devices trusted through the old one must prove themselves again.
		if err := RevokeAdminSessions(ctx, &current, sessionsEnd(ctx)); err != nil {
			return err
		}

		return by.Audit(ctx, entry("admin.phone_changed", map[string]any{"phone": []string{before, current.MaskedPhone()}}))
	})
}

// DeactivateAdmin stops the admin from logging in and ends their sessions. The last active super admin stays.
func DeactivateAdmin(ctx context.Context, target *models.Admin, by models.AdminActor, reason string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := keepASuperAdmin(ctx, target.ID); err != nil {
			return err
		}

		now := date.Now(ctx)
		// A pending setup link must not outlive the account.
		_, err := model.Query[models.Admin]().WhereEq("id", target.ID).Update(ctx, db.Values{
			"deactivated_at": now, "invitation_token_hash": nil, "invitation_expires_at": nil,
		})
		if err != nil {
			return err
		}
		target.DeactivatedAt = &now
		target.InvitationTokenHash, target.InvitationExpiresAt = nil, nil

		if err := RevokeAdminSessions(ctx, target, sessionsEnd(ctx)); err != nil {
			return err
		}

		return auditAdmin(ctx, by, target, "admin.deactivated", reason)
	})
}

// ReactivateAdmin lets the admin log in again. Sessions from before the deactivation stay ended.
func ReactivateAdmin(ctx context.Context, target *models.Admin, by models.AdminActor, reason string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		_, err := model.Query[models.Admin]().WhereEq("id", target.ID).Update(ctx, db.Values{"deactivated_at": nil})
		if err != nil {
			return err
		}
		target.DeactivatedAt = nil

		return auditAdmin(ctx, by, target, "admin.reactivated", reason)
	})
}

// EndAdminSessions logs the admin out everywhere.
func EndAdminSessions(ctx context.Context, target *models.Admin, by models.AdminActor, reason string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := RevokeAdminSessions(ctx, target, sessionsEnd(ctx)); err != nil {
			return err
		}

		return auditAdmin(ctx, by, target, "admin.sessions_ended", reason)
	})
}

func auditAdmin(ctx context.Context, by models.AdminActor, target *models.Admin, action, reason string) error {
	return by.Audit(ctx, models.AuditEntry{
		Action: action, SubjectType: "admin", SubjectID: &target.ID, CountryID: &target.CountryID, Reason: nullable(reason),
	})
}

// lockActiveSuperAdmins locks and returns the admins who can log in and hold the Super admin role. Run it inside
// a transaction before changing any admin, so two requests cannot both leave the platform without one.
func lockActiveSuperAdmins(ctx context.Context) ([]int64, error) {
	return activeSuperAdmins(ctx).OrderBy("admins.id").LockForUpdate().Pluck[int64](ctx, "admins.id")
}

// activeSuperAdmins selects the admins who can log in and hold the Super admin role.
func activeSuperAdmins(ctx context.Context) *db.Query {
	return db.Table("admins").
		Join("admin_roles", "admin_roles.admin_id", "=", "admins.id").
		Join("roles", "roles.id", "=", "admin_roles.role_id").
		WhereEq("roles.is_super_admin", true).
		WhereNull("admins.deactivated_at").
		WhereNotNull("admins.password").
		WhereGroup(func(q *db.Query) *db.Query {
			return q.WhereNull("admin_roles.expires_at").OrWhereGt("admin_roles.expires_at", date.Now(ctx))
		})
}

// keepASuperAdmin refuses to take the last active super admin out of use.
func keepASuperAdmin(ctx context.Context, adminID int64) error {
	supers, err := lockActiveSuperAdmins(ctx)
	if err != nil {
		return err
	}
	if slices.Contains(supers, adminID) && len(supers) <= 1 {
		return ErrLastSuperAdmin
	}

	return nil
}

// loadRoles returns the roles with these ids, or a validation error when one does not exist.
func loadRoles(ctx context.Context, ids []int64) ([]models.Role, error) {
	ids = slices.Compact(slices.Sorted(slices.Values(ids)))
	if len(ids) == 0 {
		return nil, nil
	}

	roles, err := model.Query[models.Role]().WhereIn("id", ids).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(roles) != len(ids) {
		return nil, fieldError(ctx, "role_ids", "Choose roles from the list.")
	}

	return roles, nil
}

// grantableRoles loads the roles and checks the granter may give each one.
func grantableRoles(ctx context.Context, granter models.PermissionSet, ids []int64) ([]models.Role, error) {
	roles, err := loadRoles(ctx, ids)
	if err != nil {
		return nil, err
	}

	return roles, checkGrantableRoles(ctx, granter, roles)
}

// checkGrantableRoles allows a Super admin role only to a super admin, and any other role only when the granter
// could give every permission in it.
func checkGrantableRoles(ctx context.Context, granter models.PermissionSet, roles []models.Role) error {
	for _, role := range roles {
		if isSuperAdminRole(&role) {
			if !granter.IsSuperAdmin() {
				return ErrCannotGrant{Permission: "super admin role", SuperAdminOnly: true}
			}

			continue
		}

		names, err := db.Table("role_permissions").WhereEq("role_id", role.ID).Pluck[string](ctx, "permission")
		if err != nil {
			return err
		}

		var known []models.Permission
		for _, name := range names {
			if info, ok := models.LookupPermission(name); ok {
				known = append(known, info.Name)
			}
		}
		if err := checkGrantable(granter, known); err != nil {
			return err
		}
	}

	return nil
}

// CanGrantRole reports whether the granter may give or remove the role.
func CanGrantRole(ctx context.Context, granter models.PermissionSet, role models.Role) (bool, error) {
	err := checkGrantableRoles(ctx, granter, []models.Role{role})
	if errors.As(err, new(ErrCannotGrant)) {
		return false, nil
	}

	return err == nil, err
}

// grantableRolesExist checks every wanted role exists, so a crafted id fails even when the admin already holds it.
func grantableRolesExist(ctx context.Context, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}

	count, err := model.Query[models.Role]().WhereIn("id", ids).Count(ctx)
	if err != nil {
		return err
	}
	if int(count) != len(ids) {
		return fieldError(ctx, "role_ids", "Choose roles from the list.")
	}

	return nil
}

// idsMissingFrom are the ids in a that b lacks.
func idsMissingFrom(a, b []int64) []int64 {
	var only []int64
	for _, id := range a {
		if !slices.Contains(b, id) {
			only = append(only, id)
		}
	}

	return only
}

func supportedCountry(ctx context.Context, id int64) (models.Country, error) {
	country, err := model.Find[models.Country](ctx, id)
	if db.IsNotFound(err) || err == nil && !country.Supported {
		return models.Country{}, fieldError(ctx, "country_id", "Choose a supported country.")
	}

	return country, err
}

// supportedCountryChange returns the new country, or nil when the admin keeps theirs.
func supportedCountryChange(ctx context.Context, current, wanted int64) (*models.Country, error) {
	if wanted == current {
		return nil, nil
	}

	country, err := supportedCountry(ctx, wanted)
	if err != nil {
		return nil, err
	}

	return &country, nil
}

func fieldError(ctx context.Context, field, message string) error {
	var invalid validation.Errors
	invalid.Add(field, lang.Get(ctx, message))

	return &web.InputError{Fields: invalid}
}

// issueToken stores a new link token that works for window, replacing any earlier one.
func issueToken(ctx context.Context, admin *models.Admin, window time.Duration) (string, error) {
	token, err := newInvitationToken()
	if err != nil {
		return "", err
	}

	hashed, expires := InvitationTokenHash(token), date.Now(ctx).Add(window)
	values := db.Values{"invitation_token_hash": hashed, "invitation_expires_at": expires}
	if _, err := model.Query[models.Admin]().WhereEq("id", admin.ID).Update(ctx, values); err != nil {
		return "", err
	}
	admin.InvitationTokenHash, admin.InvitationExpiresAt = &hashed, &expires

	return token, nil
}

func inviterName(ctx context.Context, by models.AdminActor) string {
	inviter, err := model.Find[models.Admin](ctx, by.AdminID)
	if err != nil {
		return ""
	}

	return inviter.Name
}

// sendAdminInvitation queues the email with the setup link, in the language of the admin who sends it.
func sendAdminInvitation(ctx context.Context, admin models.Admin, token, inviter string) error {
	link, err := urls.Route(ctx, "admin.invitation.edit", "token", token)
	if err != nil {
		return err
	}

	app := config.From(ctx).App.Name

	return mail.To(admin).Queue(ctx, mails.AdminInvitation{
		Subject:  lang.Get(ctx, "You are invited to the :app admin area", "app", app),
		Heading:  lang.Get(ctx, "Set up your admin account"),
		Greeting: lang.Get(ctx, "Hello :name,", "name", admin.Name),
		Intro: lang.Get(ctx, ":inviter invited you to the :app admin area. Choose a password to start.",
			"inviter", inviter, "app", app),
		Button:   lang.Get(ctx, "Set up my account"),
		URL:      link,
		Expiry:   lang.Get(ctx, "The link works for :hours hours.", "hours", int(InvitationWindow.Hours())),
		Fallback: lang.Get(ctx, "If the button does not work, copy this address into your browser:"),
	})
}
