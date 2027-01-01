package picture

import (
	"context"
	"image"
	_ "image/jpeg" // registers the decoders image.DecodeConfig reads the size with
	_ "image/png"
	"log/slog"

	"go.laravel.com/lang"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/admin"
	"app/models"
)

const (
	dir = "admin-pictures"

	minSide = 32
	maxSide = 4000
)

// UpdatePicture is the picture form. Only the logged-in admin's own picture can change: the route has no id.
type UpdatePicture struct {
	Picture *web.Upload `json:"picture"`
}

func (f *UpdatePicture) Rules(*web.Request) (validation.Rules, error) {
	return validation.For(f,
		rule.Field(&f.Picture, rule.Required, rule.Image, rule.Max(2048), rule.Func(jpegOrPNGOfAllowedSize)),
	), nil
}

// jpegOrPNGOfAllowedSize checks the file's contents, not its name: the type is sniffed and the size read from the
// header only, so an oversized image is refused without being decoded.
func jpegOrPNGOfAllowedSize(ctx context.Context, field validation.Field) error {
	file, ok := field.File()
	if !ok {
		return nil
	}

	if kind := file.ContentType(); kind != "image/jpeg" && kind != "image/png" {
		return field.Fail(lang.Get(ctx, "The picture must be a JPEG or PNG image."))
	}

	reader, err := file.Open()
	if err != nil {
		return err
	}
	defer reader.Close()

	config, _, err := image.DecodeConfig(reader)
	if err != nil {
		return field.Fail(lang.Get(ctx, "The picture must be a JPEG or PNG image."))
	}
	if config.Width < minSide || config.Height < minSide || config.Width > maxSide || config.Height > maxSide {
		return field.Fail(lang.Get(ctx, "The picture must be between :min and :max pixels wide and high.", "min", minSide, "max", maxSide))
	}

	return nil
}

// PUT /admin/account/picture
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[UpdatePicture]()
	if err != nil {
		return web.Fail(err)
	}

	current := *r.User[models.Admin]()

	path, err := form.Picture.Store(r, storage.Use(admin.PictureDisk), dir)
	if err != nil {
		return web.Fail(err)
	}

	old, err := actions.SetAdminPicture(r, &current, &path, admin.Actor(r))
	if err != nil {
		_ = storage.Use(admin.PictureDisk).Delete(r, path)

		return web.Fail(err)
	}

	removeFile(r, old)

	return web.RedirectRoute("admin.account.show").With("status", lang.Get(r, "Your picture was saved."))
}

// DELETE /admin/account/picture
func Destroy(r *web.Request) *web.Response {
	current := *r.User[models.Admin]()
	if current.Picture == nil {
		return web.RedirectRoute("admin.account.show")
	}

	old, err := actions.SetAdminPicture(r, &current, nil, admin.Actor(r))
	if err != nil {
		return web.Fail(err)
	}

	removeFile(r, old)

	return web.RedirectRoute("admin.account.show").With("status", lang.Get(r, "Your picture was removed."))
}

// removeFile deletes a replaced file. A failure only leaves an orphan, because the change is already saved.
func removeFile(r *web.Request, path *string) {
	if path == nil {
		return
	}
	if err := storage.Use(admin.PictureDisk).Delete(r, *path); err != nil {
		slog.ErrorContext(r, "old admin picture not removed", "error", err)
	}
}
