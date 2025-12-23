-- Clear existing sample data
TRUNCATE TABLE projects RESTART IDENTITY CASCADE;
TRUNCATE TABLE experiences RESTART IDENTITY CASCADE;

-- Insert projects matching the React portfolio design
INSERT INTO projects (title, description, tech_stack, project_url, image_url) VALUES
(
    'E-Commerce Platform',
    'Full-featured e-commerce platform with payment integration, user authentication, and admin dashboard built with React, Node.js, and MongoDB.',
    'React, Node.js, MongoDB, Stripe, Redux',
    'https://github.com/Andre018-zuliani/ecommerce-platform',
    'https://placehold.co/600x400/1e293b/64748b?text=E-Commerce+Platform'
),
(
    'Task Management App',
    'Real-time collaborative task management application with drag-and-drop interface, notifications, and team features using Next.js and Firebase.',
    'Next.js, Firebase, Tailwind CSS, TypeScript, Socket.io',
    'https://github.com/Andre018-zuliani/task-manager',
    'https://placehold.co/600x400/1e293b/64748b?text=Task+Manager'
),
(
    'Weather Dashboard',
    'Responsive weather dashboard with real-time data, forecasts, and beautiful visualizations using React, Express, and OpenWeather API.',
    'React, Express, Chart.js, OpenWeather API, CSS3',
    'https://github.com/Andre018-zuliani/weather-dashboard',
    'https://placehold.co/600x400/1e293b/64748b?text=Weather+Dashboard'
),
(
    'Social Media API',
    'RESTful API for a social media platform with user authentication, posts, comments, and real-time notifications using Django and PostgreSQL.',
    'Django, PostgreSQL, Redis, Docker, JWT',
    'https://github.com/Andre018-zuliani/social-media-api',
    'https://placehold.co/600x400/1e293b/64748b?text=Social+Media+API'
);

-- Insert sample experiences
INSERT INTO experiences (company, position, description, start_date, end_date) VALUES
(
    'Tech Innovators Ltd.',
    'Senior Full-Stack Developer',
    'Led development of multiple web applications using modern tech stack. Implemented CI/CD pipelines and mentored junior developers. Improved code quality and reduced bugs by 45%.',
    '2022-01-01',
    NULL
),
(
    'Digital Solutions Inc.',
    'Full-Stack Developer',
    'Developed and maintained web applications using React, Node.js, and PostgreSQL. Collaborated with cross-functional teams to deliver high-quality products on time.',
    '2020-06-01',
    '2021-12-31'
),
(
    'StartUp Ventures',
    'Junior Web Developer',
    'Built responsive web interfaces and RESTful APIs. Participated in agile development process and learned best practices in software development.',
    '2019-03-01',
    '2020-05-31'
);
