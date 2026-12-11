package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"movietrack/internal/middleware"
)

// RouterDeps bundles all handlers and middleware dependencies needed to mount HTTP routes.
type RouterDeps struct {
	JWTManager *middleware.JWTManager
	Auth       *AuthHandler
	Genre      *GenreHandler
	Title      *TitleHandler
	Watchlist  *WatchlistHandler
	Review     *ReviewHandler
}

// NewRouter builds and configures the Chi HTTP router for MovieTrack.
func NewRouter(deps RouterDeps) http.Handler {
	r := chi.NewRouter()

	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Timeout(30 * time.Second))

	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, Envelope{
			Success: false,
			Error:   "endpoint not found",
		})
	})

	r.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusMethodNotAllowed, Envelope{
			Success: false,
			Error:   "method not allowed",
		})
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		writeSuccess(w, http.StatusOK, "MovieTrack API is healthy", map[string]string{
			"status": "ok",
		})
	})

	r.Route("/api/v1", func(api chi.Router) {
		// Public authentication routes
		api.Post("/auth/register", deps.Auth.Register)
		api.Post("/auth/login", deps.Auth.Login)

		// Public read-only catalog routes
		api.Get("/genres", deps.Genre.List)
		api.Get("/genres/{id}", deps.Genre.GetByID)
		api.Get("/titles", deps.Title.List)
		api.Get("/titles/{id}", deps.Title.GetByID)
		api.Get("/titles/{id}/reviews", deps.Review.ListByTitle)

		// Protected routes requiring a valid JWT Bearer token
		api.Group(func(protected chi.Router) {
			protected.Use(middleware.Authenticate(deps.JWTManager))

			// User profile
			protected.Get("/auth/me", deps.Auth.Me)
			protected.Put("/auth/me", deps.Auth.UpdateMe)

			// Genre management (CRUD)
			protected.Post("/genres", deps.Genre.Create)
			protected.Put("/genres/{id}", deps.Genre.Update)
			protected.Delete("/genres/{id}", deps.Genre.Delete)

			// Movie & Series catalog (CRUD)
			protected.Post("/titles", deps.Title.Create)
			protected.Put("/titles/{id}", deps.Title.Update)
			protected.Delete("/titles/{id}", deps.Title.Delete)

			// Personal watchlist tracker (CRUD)
			protected.Get("/watchlist", deps.Watchlist.List)
			protected.Post("/watchlist", deps.Watchlist.Add)
			protected.Get("/watchlist/{id}", deps.Watchlist.GetByID)
			protected.Put("/watchlist/{id}", deps.Watchlist.Update)
			protected.Delete("/watchlist/{id}", deps.Watchlist.Delete)

			// Title reviews (Create, Update, Delete)
			protected.Post("/titles/{id}/reviews", deps.Review.Create)
			protected.Put("/reviews/{id}", deps.Review.Update)
			protected.Delete("/reviews/{id}", deps.Review.Delete)
		})
	})

	return r
}
