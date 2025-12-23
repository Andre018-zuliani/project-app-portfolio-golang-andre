-- Create projects table
CREATE TABLE IF NOT EXISTS projects (
    id SERIAL PRIMARY KEY,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    tech_stack VARCHAR(500) NOT NULL,
    project_url VARCHAR(500),
    image_url VARCHAR(500),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create experiences table
CREATE TABLE IF NOT EXISTS experiences (
    id SERIAL PRIMARY KEY,
    company VARCHAR(200) NOT NULL,
    position VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    start_date DATE NOT NULL,
    end_date DATE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create contacts table
CREATE TABLE IF NOT EXISTS contacts (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) NOT NULL,
    subject VARCHAR(200) NOT NULL,
    message TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Create indexes for better query performance
CREATE INDEX idx_projects_created_at ON projects(created_at DESC);
CREATE INDEX idx_experiences_start_date ON experiences(start_date DESC);
CREATE INDEX idx_contacts_created_at ON contacts(created_at DESC);

-- Insert sample data for projects
INSERT INTO projects (title, description, tech_stack, project_url, image_url) VALUES
('E-Commerce Platform', 'Full-featured online shopping platform with payment integration, inventory management, and order tracking.', 'Go, PostgreSQL, React, Stripe', 'https://github.com/example/ecommerce', 'https://via.placeholder.com/400x300'),
('Task Management API', 'RESTful API for task and project management with authentication, role-based access control, and real-time updates.', 'Go, Chi, JWT, WebSocket, PostgreSQL', 'https://github.com/example/task-api', 'https://via.placeholder.com/400x300'),
('Blog Platform', 'Modern blogging platform with markdown support, commenting system, and SEO optimization.', 'Go, PostgreSQL, HTML Templates, TailwindCSS', 'https://github.com/example/blog', 'https://via.placeholder.com/400x300');

-- Insert sample data for experiences
INSERT INTO experiences (company, position, description, start_date, end_date) VALUES
('Tech Solutions Inc.', 'Senior Backend Developer', 'Led development of microservices architecture using Go and Kubernetes. Improved system performance by 40% and reduced deployment time by 60%.', '2022-01-01', NULL),
('Digital Innovations', 'Backend Developer', 'Developed RESTful APIs and database schemas for various client projects. Worked with PostgreSQL, MongoDB, and Redis for data storage solutions.', '2020-06-01', '2021-12-31'),
('Startup Labs', 'Junior Developer', 'Built web applications using Go and React. Participated in code reviews, testing, and deployment processes.', '2019-03-01', '2020-05-31');

COMMENT ON TABLE projects IS 'Stores portfolio projects information';
COMMENT ON TABLE experiences IS 'Stores work experience history';
COMMENT ON TABLE contacts IS 'Stores contact form submissions';
