package dto

// ProjectRequest represents the request body for creating/updating a project
type ProjectRequest struct {
	Title       string `json:"title" validate:"required,min=3,max=200"`
	Description string `json:"description" validate:"required,min=10,max=1000"`
	TechStack   string `json:"tech_stack" validate:"required,min=2,max=500"`
	ProjectURL  string `json:"project_url" validate:"omitempty,url"`
	ImageURL    string `json:"image_url" validate:"omitempty,url"`
}

// ExperienceRequest represents the request body for creating/updating an experience
type ExperienceRequest struct {
	Company     string `json:"company" validate:"required,min=2,max=200"`
	Position    string `json:"position" validate:"required,min=2,max=200"`
	Description string `json:"description" validate:"required,min=10,max=1000"`
	StartDate   string `json:"start_date" validate:"required"` // Format: YYYY-MM-DD
	EndDate     string `json:"end_date" validate:"omitempty"`  // Format: YYYY-MM-DD, empty for current
}

// ContactRequest represents the request body for contact form submission
type ContactRequest struct {
	Name    string `json:"name" validate:"required,min=2,max=100"`
	Email   string `json:"email" validate:"required,email"`
	Subject string `json:"subject" validate:"required,min=3,max=200"`
	Message string `json:"message" validate:"required,min=10,max=2000"`
}

// Response represents a generic API response
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}
