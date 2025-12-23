BEGIN;

TRUNCATE TABLE projects RESTART IDENTITY CASCADE;

INSERT INTO projects (title, description, tech_stack, project_url, image_url) VALUES
    (
        'project app portfolio',
        'A modern e-commerce platform built with MERN stack, featuring user authentication, product management, and payment integration.',
        'go, HTML, CSS, JS, SQL',
        'https://github.com/username/ecommerce-platform',
        'assets/img/project-app-portfolio.png'
    ),
    (
        'Project App Inventaris CLI',
        'A command-line interface application for managing inventory, built with Go to enhance productivity and organization.',
        'go, CLI, CMD, SQL',
        'https://github.com/Andre018-zuliani/project-app-inventaris-cli-andre',
        'assets/img/project-inventaris.png'
    ),
    (
        'Project App Todo List CLI',
        'A command-line interface application for managing a todo list, built with Go to enhance productivity and organization.',
        'go, CLI, CMD',
        'https://github.com/Andre018-zuliani/project-app-todo-list-cli-Andre-Zuliani',
        'assets/img/project-todo.png'
    ),
    (
        'Project App CLI Scripting OS',
        'A command-line interface application for managing projects and tasks, built with shell scripting to enhance productivity and organization.',
        'Shell, CMD',
        'https://github.com/Andre018-zuliani/project-app-cli-scripting-os-Andre-Zuliani',
        'assets/img/project-cli.png'
    );

COMMIT;
