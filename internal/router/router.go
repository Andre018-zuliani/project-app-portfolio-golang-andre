package router

import (
	"context"
	"html/template"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/config"
	"project-app-portfolio-golang-andre/internal/handler"
	"project-app-portfolio-golang-andre/internal/repository"
	"project-app-portfolio-golang-andre/internal/service"
	"project-app-portfolio-golang-andre/internal/util"
)

// NewRouter creates and configures the Chi router with all routes and middleware
func NewRouter(cfg config.Config, logger *zap.Logger) *chi.Mux {
	r := chi.NewRouter()

	// Middleware stack
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))

	// Static assets (CSS/JS/Images)
	fileServer := http.FileServer(http.Dir("assets"))
	r.Handle("/static/*", http.StripPrefix("/static/", fileServer))
	r.Handle("/assets/*", http.StripPrefix("/assets/", fileServer))

	// Database connection
	ctx := context.Background()
	db, err := pgxpool.New(ctx, cfg.DBUrl)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	// Test database connection
	if err := db.Ping(ctx); err != nil {
		logger.Fatal("Failed to ping database", zap.Error(err))
	}
	logger.Info("Database connection established successfully")

	// Initialize validator
	validator := util.NewValidator()

	// Initialize repositories
	projectRepo := repository.NewProjectRepo(db)
	expRepo := repository.NewExperienceRepo(db)
	contactRepo := repository.NewContactRepo(db)

	// Initialize services
	projectService := service.NewProjectService(projectRepo, logger)
	expService := service.NewExperienceService(expRepo, logger)
	contactService := service.NewContactService(contactRepo, logger)

	// Initialize API handlers
	apiProjectHandler := handler.NewAPIProjectHandler(projectService, validator, logger)
	apiExpHandler := handler.NewAPIExperienceHandler(expService, validator, logger)
	apiContactHandler := handler.NewAPIContactHandler(contactService, validator, logger)

	// Initialize template with all sections
	tpl := template.Must(template.ParseGlob("templates/*.html"))

	// Initialize home handler for modern portfolio
	homeHandler := handler.NewHomeHandler(tpl, projectService, expService, contactService, logger)

	// Web routes (HTML)
	r.Get("/", homeHandler.HomeHandler)

	// API routes (REST)
	r.Route("/api", func(r chi.Router) {
		// Projects API
		r.Route("/projects", func(r chi.Router) {
			r.Get("/", apiProjectHandler.GetAllProjects)
			r.Post("/", apiProjectHandler.CreateProject)
			r.Get("/{id}", apiProjectHandler.GetProjectByID)
			r.Put("/{id}", apiProjectHandler.UpdateProject)
			r.Delete("/{id}", apiProjectHandler.DeleteProject)
		})

		// Experiences API
		r.Route("/experiences", func(r chi.Router) {
			r.Get("/", apiExpHandler.GetAllExperiences)
			r.Post("/", apiExpHandler.CreateExperience)
			r.Get("/{id}", apiExpHandler.GetExperienceByID)
			r.Put("/{id}", apiExpHandler.UpdateExperience)
			r.Delete("/{id}", apiExpHandler.DeleteExperience)
		})

		// Contacts API
		r.Route("/contacts", func(r chi.Router) {
			r.Get("/", apiContactHandler.GetAllContacts)
			r.Post("/", apiContactHandler.CreateContact)
		})
	})

	logger.Info("Router initialized successfully")
	return r
}
