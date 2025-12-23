package handler

import (
	"html/template"
	"net/http"

	"go.uber.org/zap"

	"project-app-portfolio-golang-andre/internal/dto"
	"project-app-portfolio-golang-andre/internal/service"
)

// WebHandler handles HTML template rendering
type WebHandler struct {
	templates       *template.Template
	projectService  service.ProjectService
	expService      service.ExperienceService
	contactService  service.ContactService
	logger          *zap.Logger
}

// NewWebHandler creates a new web handler
func NewWebHandler(
	tpl *template.Template,
	projectSvc service.ProjectService,
	expSvc service.ExperienceService,
	contactSvc service.ContactService,
	logger *zap.Logger,
) *WebHandler {
	return &WebHandler{
		templates:      tpl,
		projectService: projectSvc,
		expService:     expSvc,
		contactService: contactSvc,
		logger:         logger,
	}
}

// PageData holds data to be passed to templates
type PageData struct {
	Title       string
	Projects    interface{}
	Experiences interface{}
	Message     string
	Error       string
}

// Index handles GET / - renders homepage with all data
func (h *WebHandler) Index(w http.ResponseWriter, r *http.Request) {
	projects, err := h.projectService.GetAllProjects(r.Context())
	if err != nil {
		h.logger.Error("Failed to fetch projects for homepage", zap.Error(err))
	}

	experiences, err := h.expService.GetAllExperiences(r.Context())
	if err != nil {
		h.logger.Error("Failed to fetch experiences for homepage", zap.Error(err))
	}

	data := PageData{
		Title:       "My Portfolio",
		Projects:    projects,
		Experiences: experiences,
	}

	if err := h.templates.ExecuteTemplate(w, "layout", data); err != nil {
		h.logger.Error("Failed to render template", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// ProjectsPage handles GET /projects - renders projects page
func (h *WebHandler) ProjectsPage(w http.ResponseWriter, r *http.Request) {
	projects, err := h.projectService.GetAllProjects(r.Context())
	if err != nil {
		h.logger.Error("Failed to fetch projects", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	data := PageData{
		Title:    "Projects",
		Projects: projects,
	}

	if err := h.templates.ExecuteTemplate(w, "layout", data); err != nil {
		h.logger.Error("Failed to render template", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// ContactPage handles GET /contact - renders contact form
func (h *WebHandler) ContactPage(w http.ResponseWriter, r *http.Request) {
	data := PageData{
		Title: "Contact Me",
	}

	if err := h.templates.ExecuteTemplate(w, "layout", data); err != nil {
		h.logger.Error("Failed to render template", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// HandleContactForm handles POST /contact - processes contact form submission
func (h *WebHandler) HandleContactForm(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.logger.Error("Failed to parse form", zap.Error(err))
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	// Extract form data (basic validation will be done in service layer)
	name := r.FormValue("name")
	email := r.FormValue("email")
	subject := r.FormValue("subject")
	message := r.FormValue("message")

	// Use a simple struct for form data
	formData := struct {
		Name    string
		Email   string
		Subject string
		Message string
	}{
		Name:    name,
		Email:   email,
		Subject: subject,
		Message: message,
	}

	// Create contact through service (which will validate)
	contact, err := h.contactService.CreateContact(r.Context(), &dto.ContactRequest{
		Name:    formData.Name,
		Email:   formData.Email,
		Subject: formData.Subject,
		Message: formData.Message,
	})

	data := PageData{
		Title: "Contact Me",
	}

	if err != nil {
		h.logger.Error("Failed to submit contact form", zap.Error(err))
		data.Error = "Failed to send message: " + err.Error()
	} else {
		h.logger.Info("Contact form submitted successfully", zap.Int("id", contact.ID))
		data.Message = "Thank you! Your message has been sent successfully."
	}

	if err := h.templates.ExecuteTemplate(w, "layout", data); err != nil {
		h.logger.Error("Failed to render template", zap.Error(err))
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
