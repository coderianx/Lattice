// Package handlers wires the Lattice HTTP API: APIRouter mounts every
// endpoint under /api/v1 and applies route-level middleware.
package handlers

import (
	"net/http"

	"github.com/coderianx/Lattice/backend/internal/handlers/auth"
	"github.com/coderianx/Lattice/backend/internal/handlers/comments"
	"github.com/coderianx/Lattice/backend/internal/handlers/posts"
	"github.com/coderianx/Lattice/backend/internal/handlers/users"
	"github.com/coderianx/Lattice/backend/internal/middlewares"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// APIRouter builds the chi mux for the Lattice API, ready to serve. The
// endpoints under /api/v1/auth are public; everything under /api/v1/users
// and /api/v1/posts requires a Bearer access token. The spa handler, when
// not nil, serves the embedded frontend at "/" and every non-API path.
func APIRouter(spa http.Handler) *chi.Mux {
	router := chi.NewRouter()

	router.Use(middleware.Logger)

	// The embedded frontend answers "/" and everything the API does not
	// claim; API routes registered below always win.
	if spa != nil {
		router.Handle("/", spa)
		router.Handle("/*", spa)
	}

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
			r.Get("/", posts.ListMyPostsHandler)
			r.Get("/user/{username}", posts.ListPostsByUsernameHandler)
			r.Get("/latest", posts.LatestPostsHandler)
			r.Get("/{id}", posts.GetPostByIdHandler)
			r.Post("/{id}/like", posts.LikePostHandler)
			r.Get("/{id}/like", posts.StatusPostLikeHandler)
			r.Delete("/{id}/like", posts.UnlikePostHandler)
			r.Delete("/{id}", posts.DeletePostHandler)

			// comment endpoints (nested under posts, auth-protected)
			r.Post("/{id}/comments", comments.CreateNewCommentHandler)
			r.Get("/{id}/comments", comments.ListPostCommentsHandler)
			r.Delete("/{id}/comments/{comment_id}", comments.DeleteCommentHandler)
		})
	})

	return router
}
