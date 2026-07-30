package routes

import (
	"github.com/mrinshad/jobtrack-backend/internal/handlers"
	"github.com/mrinshad/jobtrack-backend/internal/middleware"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func SetupRoutes(companyHandler *handlers.CompanyHandler, roleHandler *handlers.RoleHandler,
	applicationHandler *handlers.ApplicationHandler, statusHistoryHandler *handlers.StatusHistoryHandler,
	communicationHandler *handlers.CommunicationHandler, dashboardHandler *handlers.DashboardHandler,
	authHandler *handlers.AuthHandler, jwtSecret string) *chi.Mux {
	r := chi.NewRouter()

	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:3000"}, // Next.js frontend
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
	}))

	r.Route("/api/v1", func(r chi.Router) {
		// Public auth routes
		r.Route("/auth", func(r chi.Router) {
			r.Post("/register", authHandler.Register)
			r.Post("/login", authHandler.Login)
		})

		// Protected routes — require valid JWT
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtSecret))

			r.Route("/companies", func(r chi.Router) {
				r.Post("/", companyHandler.Create)
				r.Get("/", companyHandler.GetAll)
				r.Put("/{id}", companyHandler.Update)
				r.Delete("/{id}", companyHandler.Delete)
				r.Get("/{id}", companyHandler.GetCompany)
			})

			r.Route("/roles", func(r chi.Router) {
				r.Post("/", roleHandler.Create)
				r.Get("/", roleHandler.GetRoles) // e.g., /api/v1/roles?company_id={id}
				// r.Put("/{id}", roleHandler.Update)
				// r.Delete("/{id}", roleHandler.Delete)
				r.Get("/{id}", roleHandler.GetRole)
			})

			r.Route("/applications", func(r chi.Router) {
				r.Post("/", applicationHandler.Create)
				r.Get("/", applicationHandler.GetAll)
				r.Put("/{id}/status", applicationHandler.UpdateStatus)
				r.Get("/{id}", applicationHandler.GetByID)
			})

			r.Route("/status-history", func(r chi.Router) {
				r.Post("/", statusHistoryHandler.Create)
				r.Get("/", statusHistoryHandler.GetHistory) // e.g., ?application_id={id}
			})

			r.Route("/communications", func(r chi.Router) {
				r.Post("/", communicationHandler.Create)
				r.Get("/", communicationHandler.GetCommunications)
			})

			r.Route("/dashboard", func(r chi.Router) {
				r.Get("/stats", dashboardHandler.GetStats)
				r.Get("/pipeline", dashboardHandler.GetPipeline)
			})
		})
	})

	return r
}

