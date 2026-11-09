# Environment Setup Guide

This guide covers setting up the development environment for the OIDC authentication application.

## Prerequisites

- Docker Desktop
- VS Code with Dev Containers extension (recommended)
- Git

## VS Code DevContainer Setup (Recommended)

1. **Install Required Software**
   - [Docker Desktop](https://www.docker.com/products/docker-desktop/)
   - [VS Code](https://code.visualstudio.com/)
   - [Dev Containers extension](https://marketplace.visualstudio.com/items?itemName=ms-vscode-remote.remote-containers)

2. **Open Project in DevContainer**
   ```bash
   git clone https://github.com/IT-TEPPEN/auth.git
   cd auth
   ```
   - Open the folder in VS Code
   - Click "Reopen in Container" when prompted
   - Wait for automatic setup to complete

3. **Verify Setup**
   ```bash
   make setup    # Install dependencies
   make dev      # Start development servers
   ```

## Manual Setup

If you prefer not to use DevContainers:

### System Requirements

- Go 1.27+
- Node.js 22+
- PostgreSQL 16+
- Make

### Setup Steps

1. **Clone Repository**
   ```bash
   git clone https://github.com/IT-TEPPEN/auth.git
   cd auth
   ```

2. **Environment Configuration**
   ```bash
   cp .env.example .env
   # Edit .env file with your configuration
   ```

3. **Start Database Services**
   ```bash
   make docker-up
   ```

4. **Install Dependencies**
   ```bash
   make setup
   ```

5. **Start Development Servers**
   ```bash
   make dev
   ```

## Available Services

| Service | URL | Description |
|---------|-----|-------------|
| Frontend | http://localhost:3000 | React development server |
| Backend API | http://localhost:8080 | Go API server |
| pgAdmin | http://localhost:8081 | Database management |

### pgAdmin Access
- Email: admin@auth.local
- Password: admin

## Development Commands

```bash
# Setup everything
make setup

# Start all development servers
make dev

# Start only backend
make dev-backend

# Start only frontend  
make dev-frontend

# Build for production
make build

# Run tests
make test

# Code formatting and linting
make lint

# View all available commands
make help
```

## Troubleshooting

### Container Issues
```bash
# Rebuild containers
docker-compose down
docker-compose up --build

# Clean Docker cache
docker system prune -a
```

### Port Conflicts
If ports 3000, 8080, or 8081 are in use:
1. Stop conflicting services
2. Or modify ports in docker-compose.yml

### Database Connection Issues
1. Ensure PostgreSQL container is running
2. Check database credentials in .env file
3. Verify DATABASE_URL format

## Next Steps

- See [Development Guide](./development-guide.md) for development workflows
- Review [ADRs](../adr/) for architecture decisions
- Check project README.md for project overview