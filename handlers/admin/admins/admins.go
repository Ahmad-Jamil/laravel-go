package admins

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

// Item is an admin as the pages show them.
type Item struct {
	ID          int64      `json:"id"`
	Name        string     `json:"name"`
	Email       string     `json:"email"`
	Picture     *string    `json:"picture"`
	Country     string     `json:"country"`
	Roles       []string   `json:"roles"`
	Status      string     `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at"`
}

// Detail is an admin on the detail page.
type Detail struct {
	Item
	// PhoneMasked is never the full number: only the edit form and the admin's own account page carry that.
	PhoneMasked string    `json:"phone_masked"`
	InvitedBy   *string   `json:"invited_by"`
	CreatedAt   time.Time `json:"created_at"`
}

type activity struct {
	Action    string    `json:"action"`
	CreatedAt time.Time `json:"created_at"`
	Subject   *string   `json:"subject"`
}

type roleRow struct {
	AdminID int64  `db:"admin_id"`
	Name    string `db:"name"`
}

func status(admin models.Admin, now time.Time) string {
	switch {
	case admin.DeactivatedAt != nil:
		return "deactivated"
	case admin.Password == nil:
		return "invited"
	case admin.LockedAt(now):
		return "locked"
	}

	return "active"
}

func items(r *web.Request, list []models.Admin) ([]Item, error) {
	ids := make([]int64, len(list))
	countryIDs := make([]int64, len(list))
	for i, a := range list {
		ids[i], countryIDs[i] = a.ID, a.CountryID
	}

	countries := map[int64]string{}
	if len(list) > 0 {
		found, err := model.Query[models.Country]().WhereIn("id", countryIDs).Get(r)
		if err != nil {
			return nil, err
		}
		for _, country := range found {
			countries[country.ID] = country.CountryName
		}
	}

	roles := map[int64][]string{}
	if len(list) > 0 {
		now := date.Now(r)
		rows, err := db.Table("admin_roles").
			Join("roles", "roles.id", "=", "admin_roles.role_id").
			WhereIn("admin_roles.admin_id", ids).
			WhereGroup(func(q *db.Query) *db.Query {
				return q.WhereNull("admin_roles.expires_at").OrWhereGt("admin_roles.expires_at", now)
			}).
			OrderBy("roles.name").
			Select("admin_roles.admin_id", "roles.name").
			Get[roleRow](r)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			roles[row.AdminID] = append(roles[row.AdminID], row.Name)
		}
	}

	now := date.Now(r)
	out := make([]Item, len(list))
	for i, a := range list {
		picture, err := admin.PictureURL(r, a.Picture)
		if err != nil {
			return nil, err
		}
		out[i] = Item{
			Picture:     picture,
			ID:          a.ID,
			Name:        a.Name,
			Email:       a.Email,
			Country:     countries[a.CountryID],
			Roles:       append([]string{}, roles[a.ID]...),
			Status:      status(a, now),
			LastLoginAt: a.LastLoginAt,
		}
	}

	return out, nil
}

// perPage is fixed: a client cannot ask for more admins at once.
const perPage = 25

// listFilter is the admin list's query string.
type listFilter struct {
	Q      string `json:"q"`
	Status string `json:"status"`
	Role   string `json:"role"`
}

var statuses = []string{"invited", "active", "locked", "deactivated"}

// apply narrows the admins to the search, status and role. The search matches the start of the name or the email,
// with LIKE wildcards in it taken literally.
func (f listFilter) apply(query *model.Builder[models.Admin], now time.Time) *model.Builder[models.Admin] {
	if search := strings.TrimSpace(f.Q); search != "" {
		escaped := models.EscapeLike(search)
		query = query.WhereGroup(func(q *model.Builder[models.Admin]) *model.Builder[models.Admin] {
			return q.WhereLike("name", "%"+escaped+"%", false).OrWhereLike("email", escaped+"%", false)
		})
	}

	switch f.Status {
	case "deactivated":
		query = query.WhereNotNull("deactivated_at")
	case "invited":
		query = query.WhereNull("deactivated_at").WhereNull("password")
	case "locked":
		query = query.WhereNull("deactivated_at").WhereNotNull("password").WhereGt("locked_until", now)
	case "active":
		query = query.WhereNull("deactivated_at").WhereNotNull("password").WhereGroup(func(q *model.Builder[models.Admin]) *model.Builder[models.Admin] {
			return q.WhereNull("locked_until").OrWhere("locked_until", "<=", now)
		})
	}

	if f.Role != "" {
		query = query.WhereIn("id", db.Table("admin_roles").
			Join("roles", "roles.id", "=", "admin_roles.role_id").
			WhereEq("roles.name", f.Role).
			WhereGroup(func(q *db.Query) *db.Query {
				return q.WhereNull("admin_roles.expires_at").OrWhereGt("admin_roles.expires_at", now)
			}).
			Select("admin_roles.admin_id"))
	}

	return query
}

// GET /admin/admins
func Index(r *web.Request) *web.Response {
	filter, err := r.Query[listFilter]()
	if err != nil {
		return web.Fail(err)
	}
	filter.Q = truncate(filter.Q, 100)
	if !slices.Contains(statuses, filter.Status) {
		filter.Status = ""
	}

	page, err := filter.apply(model.Query[models.Admin](), date.Now(r)).
		OrderBy("name").OrderBy("id").
		Paginate(r, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	page = page.WithQueryString()

	found, err := items(r, page.Items())
	if err != nil {
		return web.Fail(err)
	}

	roles, err := model.Query[models.Role]().OrderBy("name").Pluck[string](r, "name")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("admin/admins/Index", inertia.Props{
		"admins":     found,
		"role_names": roles,
		"can_invite": r.User[models.Admin]().Permissions.Has(models.AdminsInvite),
		"filters":    filter,
		"page": map[string]any{
			"current_page":  page.CurrentPage(),
			"last_page":     page.LastPage(),
			"total":         page.Total(),
			"prev_page_url": nullIfEmpty(page.PreviousPageURL()),
			"next_page_url": nullIfEmpty(page.NextPageURL()),
		},
	})
}

func truncate(s string, max int) string {
	if runes := []rune(s); len(runes) > max {
		return string(runes[:max])
	}

	return s
}

func nullIfEmpty(s string) *string {
	if s == "" {
		return nil
	}

	return &s
}

// GET /admin/admins/{admin}
func Show(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.Admin](r)
	if err != nil {
		return web.Fail(err)
	}

	found, err := items(r, []models.Admin{target})
	if err != nil {
		return web.Fail(err)
	}
	detail := Detail{Item: found[0], PhoneMasked: target.MaskedPhone(), CreatedAt: target.CreatedAt}
	if target.InvitedBy != nil {
		if inviter, err := model.Find[models.Admin](r, *target.InvitedBy); err == nil {
			detail.InvitedBy = &inviter.Name
		}
	}

	logs, err := db.Table("audit_logs").
		WhereEq("actor_type", models.AuditActorAdmin).
		WhereEq("actor_id", target.ID).
		OrderByDesc("id").
		Limit(20).
		Get[logRow](r)
	if err != nil {
		return web.Fail(err)
	}
	recent := make([]activity, len(logs))
	for i, row := range logs {
		recent[i] = activity{Action: row.Action, CreatedAt: row.CreatedAt}
		if row.SubjectType != nil {
			subject := *row.SubjectType
			if row.SubjectID != nil {
				subject = subject + " #" + strconv.FormatInt(*row.SubjectID, 10)
			}
			recent[i].Subject = &subject
		}
	}

	current := r.User[models.Admin]()
	permissions := current.Permissions

	return inertia.Render("admin/admins/Show", inertia.Props{
		"target":          detail,
		"recent_activity": recent,
		"is_self":         target.ID == current.ID,
		"can": map[string]bool{
			"edit":       permissions.Has(models.AdminsEdit),
			"invite":     permissions.Has(models.AdminsInvite),
			"deactivate": permissions.Has(models.AdminsDeactivate),
		},
	})
}

type logRow struct {
	Action      string    `db:"action"`
	SubjectType *string   `db:"subject_type"`
	SubjectID   *int64    `db:"subject_id"`
	CreatedAt   time.Time `db:"created_at"`
}

type countryOption struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	PhoneExtension string `json:"phone_extension"`
}

type roleOption struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Grantable bool   `json:"grantable"`
}

type formAdmin struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Email     string  `json:"email"`
	Phone     string  `json:"phone"`
	CountryID int64   `json:"country_id"`
	RoleIDs   []int64 `json:"role_ids"`
}

func form(r *web.Request, target *models.Admin) *web.Response {
	granter := r.User[models.Admin]().Permissions

	countries, err := model.Query[models.Country]().WhereEq("supported", true).OrderBy("country_name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	options := make([]countryOption, len(countries))
	for i, country := range countries {
		options[i] = countryOption{ID: country.ID, Name: country.CountryName, PhoneExtension: country.PhoneExtension}
	}

	held := []int64{}
	var prop *formAdmin
	if target != nil {
		held, err = db.Table("admin_roles").WhereEq("admin_id", target.ID).OrderBy("role_id").Pluck[int64](r, "role_id")
		if err != nil {
			return web.Fail(err)
		}
		prop = &formAdmin{ID: target.ID, Name: target.Name, Email: target.Email, CountryID: target.CountryID, RoleIDs: held}
		if target.Phone != nil {
			prop.Phone = *target.Phone
		}
	}

	all, err := model.Query[models.Role]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	roles := []roleOption{}
	for _, role := range all {
		grantable, err := actions.CanGrantRole(r, granter, role)
		if err != nil {
			return web.Fail(err)
		}

		isSuper := role.IsSuperAdmin != nil && *role.IsSuperAdmin
		// Only a super admin sees the Super admin role, unless this admin already holds it.
		if isSuper && !granter.IsSuperAdmin() && !slices.Contains(held, role.ID) {
			continue
		}
		roles = append(roles, roleOption{ID: role.ID, Name: role.Name, Grantable: grantable})
	}

	return inertia.Render("admin/admins/Form", inertia.Props{"target": prop, "countries": options, "roles": roles})
}

// GET /admin/admins/create
func Create(r *web.Request) *web.Response {
	return form(r, nil)
}

// GET /admin/admins/{admin}/edit
func Edit(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.Admin](r)
	if err != nil {
		return web.Fail(err)
	}

	return form(r, &target)
}

// InviteForm is the invite form.
type InviteForm struct {
	Name      string  `json:"name"`
	Email     string  `json:"email" transform:"lowercase"`
	Phone     string  `json:"phone"`
	CountryID int64   `json:"country_id"`
	RoleIDs   []int64 `json:"role_ids"`
}

func (f *InviteForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(2), rule.Max(100)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Phone, rule.Required, rule.Max(30)),
		rule.Field(&f.CountryID, rule.Required),
	)
}

// POST /admin/admins
func Store(r *web.Request) *web.Response {
	input, err := r.Validate[InviteForm]()
	if err != nil {
		return web.Fail(err)
	}

	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	invited, err := actions.InviteAdminByEmail(r, actions.InviteAdmin{
		Name: input.Name, Email: input.Email, Phone: input.Phone, CountryID: input.CountryID, RoleIDs: input.RoleIDs,
	}, *r.User[models.Admin](), admin.Actor(r), reason)
	if err != nil {
		return admin.Refuse(r, err)
	}

	return web.RedirectRoute("admin.admins.show", "admin", invited.ID).
		With("status", lang.Get(r, "Invitation sent to :email.", "email", invited.Email))
}

// UpdateForm is the edit form: roles, country and phone. An empty phone keeps the current one.
type UpdateForm struct {
	Phone     string  `json:"phone"`
	CountryID int64   `json:"country_id"`
	RoleIDs   []int64 `json:"role_ids"`
}

func (f *UpdateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CountryID, rule.Required),
		rule.Field(&f.Phone, rule.Max(30)),
	)
}

// PUT /admin/admins/{admin}
func Update(r *web.Request) *web.Response {
	target, err := model.FromRoute[models.Admin](r)
	if err != nil {
		return web.Fail(err)
	}

	input, err := r.Validate[UpdateForm]()
	if err != nil {
		return web.Fail(err)
	}
	reason, err := admin.Reason(r)
	if err != nil {
		return web.Fail(err)
	}

	err = actions.UpdateAdmin(r, &target, actions.AdminChanges{CountryID: input.CountryID, Phone: input.Phone, RoleIDs: input.RoleIDs},
		*r.User[models.Admin](), admin.Actor(r), reason)
	if err != nil {
		return admin.Refuse(r, err)
	}

	return web.RedirectRoute("admin.admins.show", "admin", target.ID).With("status", lang.Get(r, "Admin updated."))
}
