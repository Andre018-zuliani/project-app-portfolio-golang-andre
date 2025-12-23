package handler

import (
	"html/template"
	"net/http"
	"strings"

	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/data"
	"project-app-portfolio-golang-andre/internal/model"
	"project-app-portfolio-golang-andre/internal/service"
)

// HomeHandler handles the modern portfolio home page
type HomeHandler struct {
	templates       *template.Template
	projectService  service.ProjectService
	expService      service.ExperienceService
	contactService  service.ContactService
	logger          *zap.Logger
}

// NewHomeHandler creates a new home handler
func NewHomeHandler(
	tpl *template.Template,
	projectSvc service.ProjectService,
	expSvc service.ExperienceService,
	contactSvc service.ContactService,
	logger *zap.Logger,
) *HomeHandler {
	return &HomeHandler{
		templates:       tpl,
		projectService:  projectSvc,
		expService:      expSvc,
		contactService:  contactSvc,
		logger:          logger,
	}
}

// ProjectView is a template-friendly version of Project
type ProjectView struct {
	ID          int
	Title       string
	Description string
	TechStack   []string // Split from comma-separated string
	ProjectURL  string
	LiveURL     string
	ImageURL    string
}

// HomeHandler renders the home page with all sections
func (h *HomeHandler) HomeHandler(w http.ResponseWriter, r *http.Request) {
	h.logger.Info("Rendering modern portfolio home page")

	// Build a map of Title -> LiveURL from static data to enrich DB entries
	liveByTitle := map[string]string{}
	for _, sp := range data.Projects {
		if sp.Title != "" && sp.Live != "" {
			liveByTitle[sp.Title] = sp.Live
		}
	}

	// Fetch projects from database
	projects, err := h.projectService.GetAllProjects(r.Context())
	if err != nil {
		h.logger.Error("Error fetching projects", zap.Error(err))
		projects = []model.Project{}
	}

	// Convert projects to template-friendly format
	projectViews := make([]ProjectView, len(projects))
	for i, p := range projects {
		techStack := []string{}
		if p.TechStack != "" {
			techStack = strings.Split(p.TechStack, ", ")
		}
		projectViews[i] = ProjectView{
			ID:          p.ID,
			Title:       p.Title,
			Description: p.Description,
			TechStack:   techStack,
			ProjectURL:  p.ProjectURL,
			LiveURL:     liveByTitle[p.Title],
			ImageURL:    p.ImageURL,
		}
	}

	// Fetch experiences from database
	experiences, err := h.expService.GetAllExperiences(r.Context())
	if err != nil {
		h.logger.Error("Error fetching experiences", zap.Error(err))
		experiences = []model.Experience{}
	}

	// Prepare template data
	data := map[string]interface{}{
		"Title":       "Andre Zuliani - Full Stack Developer",
		"Projects":    projectViews,
		"Experiences": experiences,
		"Skills":      data.Skills,
		"Description": "Full-Stack Developer Portfolio",
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := h.templates.ExecuteTemplate(w, "base.html", data); err != nil {
		h.logger.Error("Error rendering template", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}
