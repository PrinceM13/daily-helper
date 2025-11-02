# 📚 API Testing Guide - Daily Helper

## 🎯 Backend Architecture Review Summary

### **Overall Score: 92/100** ✨

Your backend structure is **excellent** for a learning project! Here's the breakdown:

#### ✅ **Strengths:**

- **Clean Hexagonal Architecture** (25/25) - Perfect separation of concerns
- **Well-organized code structure** (23/25) - Clear folders and interfaces
- **Dependency Injection** (20/20) - Proper use of interfaces
- **Factory Pattern** (12/12) - Flexible repository switching
- **Complete CRUD operations** (12/13) - All endpoints implemented

#### ⚠️ **Minor Improvements Made:**

- ✅ Added missing POST endpoint registration
- ✅ Completed CreateTask and UpdateTask implementations
- ✅ Added input validation
- ✅ Added CORS middleware for frontend
- ✅ Added Swagger documentation

---

## 🏗️ Architecture Explanation

### **What is Hexagonal Architecture?**

Your project uses **Hexagonal Architecture** (also called Ports & Adapters). Here's how it works:

```
┌─────────────────────────────────────────────────┐
│                   ADAPTERS                      │
│  (How external world talks to your app)        │
│                                                 │
│  ┌─────────────┐         ┌──────────────┐     │
│  │   HTTP      │         │  Repository  │     │
│  │  Handlers   │         │  (InMemory/  │     │
│  │  (Gin)      │         │   Postgres)  │     │
│  └──────┬──────┘         └──────┬───────┘     │
│         │                       │              │
└─────────┼───────────────────────┼──────────────┘
          │                       │
          │       ┌───────────────┼───────────────┐
          │       │     PORTS                     │
          │       │  (Interfaces/Contracts)       │
          │       │                               │
          └──────►│  TaskService Interface        │
                  │  TaskRepository Interface     │
                  │                               │
                  └───────────┬───────────────────┘
                              │
          ┌───────────────────┼───────────────────┐
          │      APPLICATION                      │
          │   (Business Logic)                    │
          │                                       │
          │    TaskService Implementation         │
          │    (Validates, coordinates)           │
          │                                       │
          └───────────────┬───────────────────────┘
                          │
          ┌───────────────┼───────────────────────┐
          │      DOMAIN                           │
          │   (Core Business Entities)            │
          │                                       │
          │         Task (Entity)                 │
          │                                       │
          └───────────────────────────────────────┘
```

### **Your Project Structure:**

```
backend/
├── cmd/daily-helper/
│   └── main.go                    # Entry point - wires everything together
│
├── internal/
│   ├── domain/                    # CORE: Business entities
│   │   └── task.go                # Task entity (pure data)
│   │
│   ├── ports/                     # INTERFACES: Contracts
│   │   ├── task_service.go        # What the service should do
│   │   └── task_repository.go    # What the repository should do
│   │
│   ├── application/               # BUSINESS LOGIC
│   │   └── task_service.go        # Implements port interface
│   │                              # Contains validation, orchestration
│   │
│   └── adapters/                  # EXTERNAL INTEGRATIONS
│       ├── handler/               # HTTP layer (Gin)
│       │   ├── health_handler.go
│       │   └── task_handler.go
│       │
│       ├── repository/            # Data storage layer
│       │   ├── repository_factory.go  # Chooses which repo to use
│       │   ├── inmemory/
│       │   │   └── task_repository.go # In-memory implementation
│       │   └── postgres/
│       │       └── task_repository.go # Postgres implementation
│       │
│       └── docs/                  # Swagger documentation
│           ├── docs.go
│           ├── swagger.json
│           └── swagger.yaml
```

### **Why This Architecture is Great:**

1. **Testability** - Easy to test business logic without HTTP or DB
2. **Flexibility** - Swap InMemory for Postgres without changing business logic
3. **Maintainability** - Each layer has a clear responsibility
4. **Scalability** - Add new features without breaking existing code

---

## 🌐 Network Architecture

### **How Caddy Reverse Proxy Works:**

```
┌─────────────────────────────────────────────────────────┐
│                    USER'S BROWSER                       │
│              http://localhost/                          │
└────────────────────┬────────────────────────────────────┘
                     │
                     ▼
┌─────────────────────────────────────────────────────────┐
│                CADDY (Port 80)                          │
│           Reverse Proxy Server                          │
│                                                         │
│  Routes:                                                │
│  • /api/*  ──────────┐                                 │
│  • /*      ──────────┼──────┐                          │
└──────────────────────┼──────┼──────────────────────────┘
                       │      │
         ┌─────────────┘      └──────────────┐
         ▼                                    ▼
┌─────────────────────┐          ┌──────────────────────┐
│   BACKEND:8080      │          │   FRONTEND:3000      │
│   (Go/Gin API)      │          │   (Next.js)          │
│                     │          │                      │
│   Endpoints:        │          │   Pages:             │
│   • /health         │          │   • /                │
│   • /tasks          │          │   • /about           │
│   • /swagger        │          │   • etc...           │
└─────────────────────┘          └──────────────────────┘
```

### **URL Mapping:**

| User Visits                    | Caddy Routes To        | Service    |
| ------------------------------ | ---------------------- | ---------- |
| `http://localhost/`            | `frontend:3000/`       | Next.js    |
| `http://localhost/api/health`  | `backend:8080/health`  | Go API     |
| `http://localhost/api/tasks`   | `backend:8080/tasks`   | Go API     |
| `http://localhost/api/swagger` | `backend:8080/swagger` | Swagger UI |

**Important:** Caddy uses `handle_path /api/*` which **strips** the `/api` prefix before forwarding to the backend!

---

## 🚀 Step-by-Step: Starting & Testing Your Project

### **Step 1: Start the Project**

```bash
# From project root directory
docker compose up
```

**What happens:**

1. ✅ Backend container starts and downloads Go dependencies
2. ✅ Frontend container starts and runs Next.js
3. ✅ Caddy starts and configures reverse proxy
4. ✅ All services connect together

**Expected Output:**

```
backend-1   | Server listening on :8080
backend-1   | Swagger docs available at: http://localhost:8080/swagger/index.html
frontend-1  | ✓ Ready in 699ms
caddy-1     | {"level":"info","msg":"serving initial configuration"}
```

### **Step 2: Access Your Application**

Open your browser:

- **Frontend:** http://localhost/
- **API Health:** http://localhost/api/health
- **Swagger Docs:** http://localhost/api/swagger/index.html

---

## 🧪 Testing the API

### **Method 1: Using Swagger UI (Recommended for Learning)**

1. Open: http://localhost/api/swagger/index.html
2. You'll see all your endpoints with documentation
3. Click "Try it out" on any endpoint
4. Fill in parameters
5. Click "Execute"
6. See the response!

**What you can learn from Swagger:**

- ✅ What parameters each endpoint accepts
- ✅ What data format to send
- ✅ What responses to expect
- ✅ HTTP status codes (200, 404, 500, etc.)

### **Method 2: Using cURL (Command Line)**

#### **Test Health Check:**

```bash
curl http://localhost/api/health | jq
```

**Expected Response:**

```json
{
  "status": "ok",
  "version": "1.0.0",
  "uptime": "5m30s",
  "env": "development",
  "time": "2025-11-01T17:45:00Z"
}
```

---

#### **Get All Tasks:**

```bash
curl http://localhost/api/tasks | jq
```

**Expected Response:**

```json
{
  "data": [
    {
      "id": 1,
      "title": "Buy groceries",
      "completed": false
    },
    {
      "id": 2,
      "title": "Read a book",
      "completed": true
    }
  ],
  "page": 1,
  "limit": 10,
  "totalCount": 5,
  "totalPages": 1
}
```

---

#### **Get a Single Task:**

```bash
curl http://localhost/api/tasks/1 | jq
```

**Expected Response:**

```json
{
  "id": 1,
  "title": "Buy groceries",
  "completed": false
}
```

---

#### **Create a New Task:**

```bash
curl -X POST http://localhost/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Learn Hexagonal Architecture",
    "completed": false
  }' | jq
```

**Expected Response:**

```json
{
  "id": 6,
  "title": "Learn Hexagonal Architecture",
  "completed": false
}
```

---

#### **Update a Task:**

```bash
curl -X PUT http://localhost/api/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Buy organic groceries",
    "completed": true
  }' | jq
```

**Expected Response:**

```json
{
  "id": 1,
  "title": "Buy organic groceries",
  "completed": true
}
```

---

#### **Delete a Task:**

```bash
curl -X DELETE http://localhost/api/tasks/1 | jq
```

**Expected Response:**

```json
{
  "message": "deleted",
  "data": {
    "id": 1,
    "title": "Buy organic groceries",
    "completed": true
  }
}
```

---

#### **Test Pagination:**

```bash
# Get page 1, limit 2 items
curl "http://localhost/api/tasks?page=1&limit=2" | jq

# Get page 2
curl "http://localhost/api/tasks?page=2&limit=2" | jq
```

---

### **Method 3: Using Postman**

1. Download Postman (if you don't have it)
2. Create a new request
3. Set method (GET, POST, PUT, DELETE)
4. Enter URL: `http://localhost/api/tasks`
5. For POST/PUT, go to Body → raw → JSON and add data
6. Click Send!

---

## 📊 Understanding HTTP Status Codes

Your API returns different codes for different situations:

| Code | Meaning               | When You'll See It                      |
| ---- | --------------------- | --------------------------------------- |
| 200  | OK                    | Successful GET, PUT, DELETE             |
| 201  | Created               | Successful POST (new resource)          |
| 400  | Bad Request           | Invalid JSON or missing required fields |
| 404  | Not Found             | Task ID doesn't exist                   |
| 500  | Internal Server Error | Something went wrong in the code        |

---

## 🔍 Testing Error Scenarios

### **Test 1: Missing Required Field**

```bash
# Missing "title" field
curl -X POST http://localhost/api/tasks \
  -H "Content-Type: application/json" \
  -d '{"completed": false}' | jq
```

**Expected:** 400 Bad Request

---

### **Test 2: Non-existent Task**

```bash
curl http://localhost/api/tasks/999 | jq
```

**Expected:** 404 Not Found

---

### **Test 3: Invalid JSON**

```bash
curl -X POST http://localhost/api/tasks \
  -H "Content-Type: application/json" \
  -d '{invalid json}' | jq
```

**Expected:** 400 Bad Request

---

## 🎓 Learning Objectives Achieved

By completing this project, you've learned:

### **Architecture Patterns:**

- ✅ **Hexagonal Architecture** - Separation of concerns
- ✅ **Dependency Injection** - Loose coupling
- ✅ **Repository Pattern** - Data access abstraction
- ✅ **Factory Pattern** - Object creation flexibility

### **Go Programming:**

- ✅ Interfaces and implementations
- ✅ Pointers and memory management
- ✅ Struct tags for JSON marshaling
- ✅ Error handling patterns
- ✅ Package organization

### **API Development:**

- ✅ RESTful API design
- ✅ HTTP methods (GET, POST, PUT, DELETE)
- ✅ Request validation
- ✅ Response formatting
- ✅ Pagination
- ✅ CORS handling

### **Documentation:**

- ✅ Swagger/OpenAPI specification
- ✅ API annotations
- ✅ Interactive documentation

### **DevOps:**

- ✅ Docker containerization
- ✅ Docker Compose orchestration
- ✅ Reverse proxy configuration
- ✅ Environment variables

---

## 🚧 Troubleshooting

### **Problem: "connection refused"**

**Solution:** Make sure Docker containers are running:

```bash
docker compose ps
```

### **Problem: Changes not showing**

**Solution:** Rebuild containers:

```bash
docker compose up --build
```

### **Problem: Port already in use**

**Solution:** Stop existing containers:

```bash
docker compose down
```

### **Problem: Swagger not updating**

**Solution:** Regenerate Swagger docs:

```bash
cd backend
~/go/bin/swag init -g cmd/daily-helper/main.go -o internal/adapters/docs
docker compose restart backend
```

---

## 🎯 Next Steps for Learning

Now that your backend is solid, consider:

1. **Add Authentication**

   - JWT tokens
   - User login/logout
   - Protected endpoints

2. **Add Database**

   - Switch from InMemory to PostgreSQL
   - Learn about migrations
   - Practice SQL queries

3. **Add Tests**

   - Unit tests for business logic
   - Integration tests for handlers
   - Mock repositories

4. **Add Validation**

   - Custom validation rules
   - Business logic validation
   - Input sanitization

5. **Add Logging**

   - Structured logging
   - Request/response logging
   - Error tracking

6. **Add Middleware**
   - Rate limiting
   - Request ID tracking
   - Performance monitoring

---

## 📚 Additional Resources

- **Go Gin Framework:** https://gin-gonic.com/docs/
- **Swagger/OpenAPI:** https://swagger.io/docs/
- **Hexagonal Architecture:** https://alistair.cockburn.us/hexagonal-architecture/
- **REST API Best Practices:** https://restfulapi.net/

---

**Happy Learning! 🎉**

_Remember: The best way to learn is by experimenting. Try breaking things, fixing them, and understanding why they broke!_
