# 🚪 Daily Helper – Useful Docker & Dev Commands

This guide helps you run and manage the project with Docker.

## 🚀 Start & Stop Containers

| Action               | Command                           |
| -------------------- | --------------------------------- |
| Start (foreground)   | `docker compose up`               |
| Start (background)   | `docker compose up -d`            |
| Rebuild & start      | `docker compose up --build`       |
| Stop all             | `docker compose down`             |
| View logs            | `docker compose logs -f`          |
| Logs (frontend only) | `docker compose logs -f frontend` |
| Restart frontend     | `docker compose restart frontend` |

## 🧰 Frontend Commands (in /frontend)

```bash
pnpm install
pnpm dev      # Run in dev mode
pnpm build    # Build for production
```

## 🔧 Backend Commands (in /backend)

```bash
go mod tidy
go run cmd/daily-helper/main.go

# Regenerate Swagger documentation after API changes
~/go/bin/swag init -g cmd/daily-helper/main.go -o internal/adapters/docs

# Build binary
go build -o bin/daily-helper ./cmd/daily-helper
```

## 🔑 Environment Variables

Place environment variables in `.env.local` for local development.

## 🧪 Testing API Endpoints

```bash
# Health check
curl http://localhost/api/health | jq

# Get all tasks
curl http://localhost/api/tasks | jq

# Get single task
curl http://localhost/api/tasks/1 | jq

# Create new task
curl -X POST http://localhost/api/tasks \
  -H "Content-Type: application/json" \
  -d '{"title": "New task", "completed": false}' | jq

# Update task
curl -X PUT http://localhost/api/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"title": "Updated task", "completed": true}' | jq

# Delete task
curl -X DELETE http://localhost/api/tasks/1 | jq
```

## 📚 Documentation

- **Swagger UI:** http://localhost/api/swagger/index.html
- **API Guide:** See `docs/API_TESTING_GUIDE.md` for detailed testing instructions

## 📁 Structure

```
/backend       # Go API
/frontend      # Next.js frontend
/docker-compose.yml
```

---

Feel free to expand this if your workflows grow.
