package router

import (
	"net/http"
	"time"

	"github.com/dlior/go-json/internal/domain/user"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewRouter(usersHandler *user.Handler) *chi.Mux {
	r := chi.NewRouter()

	// Middlewares
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	// r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(time.Minute))

	// Health route
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Users routes
	r.Route("/users", func(r chi.Router) {
		r.Get("/", usersHandler.GetAllUsers)
		r.Get("/{id}", usersHandler.GetUserById)
		// r.Post("/", usersHandler.CreateUser)
		// r.Put("/{id}", usersHandler.UpdateUser)
		// r.Delete("/{id}", usersHandler.DeleteUser)
	})

	return r
}
