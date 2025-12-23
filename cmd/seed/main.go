package main

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	
	// Connect to database
	dbURL := "postgres://postgres:postgres123@localhost:5432/portfolio_db?sslmode=disable"
	db, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Clear existing data
	_, err = db.Exec(ctx, "TRUNCATE TABLE projects RESTART IDENTITY CASCADE")
	if err != nil {
		log.Fatal("Failed to truncate projects:", err)
	}

	_, err = db.Exec(ctx, "TRUNCATE TABLE experiences RESTART IDENTITY CASCADE")
	if err != nil {
		log.Fatal("Failed to truncate experiences:", err)
	}

	// Insert projects
	projects := []struct {
		title       string
		description string
		techStack   string
		projectURL  string
		imageURL    string
	}{
		{
			"E-Commerce Platform",
			"Full-featured e-commerce platform with payment integration, user authentication, and admin dashboard built with React, Node.js, and MongoDB.",
			"React, Node.js, MongoDB, Stripe, Redux",
			"https://github.com/Andre018-zuliani/ecommerce-platform",
			"https://placehold.co/600x400/1e293b/64748b?text=E-Commerce+Platform",
		},
		{
			"Task Management App",
			"Real-time collaborative task management application with drag-and-drop interface, notifications, and team features using Next.js and Firebase.",
			"Next.js, Firebase, Tailwind CSS, TypeScript, Socket.io",
			"https://github.com/Andre018-zuliani/task-manager",
			"https://placehold.co/600x400/1e293b/64748b?text=Task+Manager",
		},
		{
			"Weather Dashboard",
			"Responsive weather dashboard with real-time data, forecasts, and beautiful visualizations using React, Express, and OpenWeather API.",
			"React, Express, Chart.js, OpenWeather API, CSS3",
			"https://github.com/Andre018-zuliani/weather-dashboard",
			"https://placehold.co/600x400/1e293b/64748b?text=Weather+Dashboard",
		},
		{
			"Social Media API",
			"RESTful API for a social media platform with user authentication, posts, comments, and real-time notifications using Django and PostgreSQL.",
			"Django, PostgreSQL, Redis, Docker, JWT",
			"https://github.com/Andre018-zuliani/social-media-api",
			"https://placehold.co/600x400/1e293b/64748b?text=Social+Media+API",
		},
	}

	for _, p := range projects {
		_, err := db.Exec(ctx,
			`INSERT INTO projects (title, description, tech_stack, project_url, image_url) 
			 VALUES ($1, $2, $3, $4, $5)`,
			p.title, p.description, p.techStack, p.projectURL, p.imageURL,
		)
		if err != nil {
			log.Fatal("Failed to insert project:", err)
		}
	}

	// Insert experiences
	experiences := []struct {
		company     string
		position    string
		description string
		startDate   string
		endDate     *string
	}{
		{
			"Tech Innovators Ltd.",
			"Senior Full-Stack Developer",
			"Led development of multiple web applications using modern tech stack. Implemented CI/CD pipelines and mentored junior developers. Improved code quality and reduced bugs by 45%.",
			"2022-01-01",
			nil,
		},
		{
			"Digital Solutions Inc.",
			"Full-Stack Developer",
			"Developed and maintained web applications using React, Node.js, and PostgreSQL. Collaborated with cross-functional teams to deliver high-quality products on time.",
			"2020-06-01",
			strPtr("2021-12-31"),
		},
		{
			"StartUp Ventures",
			"Junior Web Developer",
			"Built responsive web interfaces and RESTful APIs. Participated in agile development process and learned best practices in software development.",
			"2019-03-01",
			strPtr("2020-05-31"),
		},
	}

	for _, e := range experiences {
		_, err := db.Exec(ctx,
			`INSERT INTO experiences (company, position, description, start_date, end_date) 
			 VALUES ($1, $2, $3, $4, $5)`,
			e.company, e.position, e.description, e.startDate, e.endDate,
		)
		if err != nil {
			log.Fatal("Failed to insert experience:", err)
		}
	}

	fmt.Println("✅ Sample data inserted successfully!")
}

func strPtr(s string) *string {
	return &s
}
