package data

type Project struct {
	ID           int
	Title        string
	Description  string
	Technologies []string
	GitHub       string
	Live         string
	Image        string
}

type Skill struct {
	Name     string
	Level    int
	Category string
}

// Portfolio data
var Projects = []Project{
	{
		ID:           1,
		Title:        "project app portfolio",
		Description:  "A modern e-commerce platform built with MERN stack, featuring user authentication, product management, and payment integration.",
		Technologies: []string{"go", "HTML", "CSS", "JS", "SQL"},
		GitHub:       "https://github.com/username/ecommerce-platform",
		Live:         "https://ecommerce-platform.com",
		Image:        "assets/img/project-app-portfolio.png",
	},
	{
		ID:           2,
		Title:        "Project App Inventaris CLI",
		Description:  "A command-line interface application for managing inventory, built with Go to enhance productivity and organization.",
		Technologies: []string{"go", "CLI", "CMD", "SQL"},
		GitHub:       "https://github.com/Andre018-zuliani/project-app-inventaris-cli-andre",
		Live:         "https://youtu.be/84HOMiINPiY?si=73BFQz_ZsQdc823C",
		Image:        "assets/img/project-inventaris.png",
	},
	{
		ID:           3,
		Title:        "Project App Todo List CLI",
		Description:  "A command-line interface application for managing a todo list, built with Go to enhance productivity and organization.",
		Technologies: []string{"go", "CLI", "CMD"},
		GitHub:       "https://github.com/Andre018-zuliani/project-app-todo-list-cli-Andre-Zuliani",
		Live:         "https://youtu.be/LkBtjl8uAXc?si=ZVjQ426cuaEH1qPC",
		Image:        "assets/img/project-todo.png",
	},
	{
		ID:           4,
		Title:        "Project App CLI Scripting OS",
		Description:  "A command-line interface application for managing projects and tasks, built with shell scripting to enhance productivity and organization.",
		Technologies: []string{"Shell", "CMD"},
		GitHub:       "https://github.com/Andre018-zuliani/project-app-cli-scripting-os-Andre-Zuliani",
		Live:         "https://youtu.be/B-4rdE9mNW8?si=ktXoH3ayeXZ93dMR",
		Image:        "assets/img/project-cli.png",
	},
}

var Skills = []Skill{
	{Name: "JavaScript", Level: 95, Category: "Frontend"},
	{Name: "React", Level: 90, Category: "Frontend"},
	{Name: "TypeScript", Level: 85, Category: "Frontend"},
	{Name: "Node.js", Level: 88, Category: "Backend"},
	{Name: "Python", Level: 82, Category: "Backend"},
	{Name: "Express", Level: 85, Category: "Backend"},
	{Name: "MongoDB", Level: 80, Category: "Database"},
	{Name: "PostgreSQL", Level: 78, Category: "Database"},
	{Name: "Docker", Level: 75, Category: "DevOps"},
	{Name: "AWS", Level: 70, Category: "DevOps"},
}

type PageData struct {
	Title       string
	Projects    []Project
	Skills      []Skill
	Description string
}
