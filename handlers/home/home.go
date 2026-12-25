package home

import (
    "go.laravel.com/inertia"
    "go.laravel.com/web"

    "app/models"
)

func Show(r *web.Request) *web.Response {
    user := r.User[models.User]()

    return inertia.Render("Home", inertia.Props{
        "user": user,
    })
}