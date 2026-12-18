# SkillTree API

SkillTree API is a RESTful backend service built with Go, Gin, and PostgreSQL. It serves as the backend for the SkillTree application, helping users organize their learning journey through structured learning paths and interconnected skills.

The API provides features for managing learning paths, creating and organizing skills, defining skill dependencies, and tracking learning progress. It also handles business logic to determine skill availability and automatically unlock the next skills when their prerequisites are completed.

The project follows a layered architecture, separating handlers, services, and repositories to keep the code organized, maintainable, and easy to extend.

## 🛠️ Tech Stack

- **Language:** Go
- **Framework:** Gin
- **Database:** PostgreSQL
- **Database Driver:** pgx
- **Migration:** golang-migrate
- **Containerization:** Docker & Docker Compose