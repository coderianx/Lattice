package handlers

import (
	"github.com/coderianx/Lattice/backend/internal/handlers/auth"
	"github.com/go-chi/chi/v5"
)

func APIRouter() *chi.Mux {
	router := chi.NewRouter()

	router.Route("/api/v1", func(r chi.Router) {

		// auth endpoints
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", auth.RegisterHandler)
			r.Post("/login", auth.LoginHandler)
			r.Post("/refresh", auth.RefreshHandler)
		})
	})

	return router
}
