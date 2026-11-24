// Package handlers wires the Lattice HTTP API: APIRouter mounts every
// endpoint under /api/v1 and applies route-level middleware.
package handlers

import (
	"github.com/coderianx/Lattice/backend/internal/handlers/auth"
	"github.com/coderianx/Lattice/backend/internal/handlers/posts"
	"github.com/coderianx/Lattice/backend/internal/handlers/users"
	"github.com/coderianx/Lattice/backend/internal/middlewares"
	"github.com/go-chi/chi/v5"
)

// APIRouter builds the chi mux for the Lattice API, ready to serve. The
// endpoints under /api/v1/auth are public; everything under /api/v1/users
// and /api/v1/posts requires a Bearer access token.
func APIRouter() *chi.Mux {
	router := chi.NewRouter()

	router.Route("/api/v1", func(r chi.Router) {

		// auth endpoints
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", auth.RegisterHandler)
			r.Post("/login", auth.LoginHandler)
			r.Post("/refresh", auth.RefreshHandler)
		})

		// user endpoints (auth-protected)
		r.Route("/users", func(r chi.Router) {
			r.Use(middlewares.Auth)

			r.Get("/me", users.GetMeHandler)
			r.Post("/me/avatar", users.UploadProfileHandler)
			r.Get("/{username}", users.GetUserHandler)
		})

		// post endpoints (auth-protected)
		r.Route("/posts", func(r chi.Router) {
			r.Use(middlewares.Auth)

			r.Post("/", posts.CreateNewPostHandler)
			r.Delete("/{id}", posts.DeletePostHandler)
		})
	})

	return router
}
