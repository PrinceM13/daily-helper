# 📖 Swagger Documentation Setup Guide

## 🎯 What is Swagger?

**Swagger** (OpenAPI) is a tool that:

- 📝 Automatically generates interactive API documentation
- 🧪 Lets you test API endpoints directly in the browser
- 📋 Shows request/response formats, parameters, and examples
- 🚀 Makes it easy for frontend developers to understand your API

## 🏗️ How Swagger Works in Your Project

```
┌──────────────────────────────────────────────────┐
│  1. You write code with Swagger annotations      │
│     (comments starting with @)                   │
└────────────────┬─────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────┐
│  2. Run: swag init command                       │
│     Scans your code and finds annotations        │
└────────────────┬─────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────┐
│  3. Generates Swagger files:                     │
│     • docs.go (Go package)                       │
│     • swagger.json (API spec)                    │
│     • swagger.yaml (API spec)                    │
└────────────────┬─────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────┐
│  4. Import docs in main.go                       │
│     _ "github.com/.../docs"                      │
└────────────────┬─────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────┐
│  5. Add Swagger handler route                    │
│     server.GET("/swagger/*any", ...)             │
└────────────────┬─────────────────────────────────┘
                 │
                 ▼
┌──────────────────────────────────────────────────┐
│  6. Access at: http://localhost/api/swagger/     │
│     Interactive UI shows all your endpoints!     │
└──────────────────────────────────────────────────┘
```

## 📝 Swagger Annotations Explained

### **1. General API Information** (in main.go)

```go
// @title           Daily Helper API
// @version         1.0
// @description     A task management API built with Go and Gin
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@dailyhelper.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /

// @schemes http https
```

**What these mean:**

- `@title` - Name shown at the top of Swagger UI
- `@version` - API version number
- `@description` - Brief description of your API
- `@host` - Default server (can be changed in UI)
- `@BasePath` - Base path for all endpoints
- `@schemes` - Supported protocols (http/https)

---

### **2. Endpoint Documentation** (in handlers)

#### **Example: GetTasks endpoint**

```go
// GetTasks godoc
// @Summary      List tasks
// @Description  Get a paginated list of all tasks
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        page   query      int  false  "Page number" default(1)
// @Param        limit  query      int  false  "Items per page" default(10)
// @Success      200    {object}   TaskListResponse
// @Failure      500    {object}   ErrorResponse
// @Router       /tasks [get]
func (h *TaskHandler) GetTasks(c *gin.Context) {
    // ... function code ...
}
```

**Breaking it down:**

| Annotation     | Meaning                           | Example                      |
| -------------- | --------------------------------- | ---------------------------- |
| `@Summary`     | Short description (shows in list) | "List tasks"                 |
| `@Description` | Longer explanation                | "Get a paginated list..."    |
| `@Tags`        | Groups endpoints together         | "tasks"                      |
| `@Accept`      | Input format endpoint accepts     | "json"                       |
| `@Produce`     | Output format endpoint returns    | "json"                       |
| `@Param`       | Define a parameter                | See below                    |
| `@Success`     | Successful response               | `200 {object} Task`          |
| `@Failure`     | Error response                    | `404 {object} ErrorResponse` |
| `@Router`      | URL path and HTTP method          | `/tasks [get]`               |

---

### **3. Parameter Types**

```go
// Query parameter (in URL: ?page=1)
// @Param  page  query  int  false  "Page number"  default(1)

// Path parameter (in URL: /tasks/:id)
// @Param  id  path  int  true  "Task ID"

// Body parameter (JSON in request body)
// @Param  task  body  domain.Task  true  "Task to create"

// Header parameter
// @Param  Authorization  header  string  true  "Bearer token"
```

**Parameter format:**

```
@Param  name  location  type  required  "description"  [default(value)]
```

- **name**: Parameter name
- **location**: Where it comes from (query/path/body/header)
- **type**: Data type (int/string/bool/object)
- **required**: true or false
- **description**: What it's for
- **default**: Optional default value

---

### **4. Model/Struct Examples**

In your domain models, add examples:

```go
type Task struct {
    ID        int     `json:"id" example:"1"`
    Title     *string `json:"title" example:"Buy groceries"`
    Completed *bool   `json:"completed" example:"false"`
}
```

The `example` tag shows up in Swagger as sample data!

---

## 🛠️ Step-by-Step: Adding Swagger to New Endpoint

Let's say you want to add a **GET /tasks/search** endpoint:

### **Step 1: Write the handler with annotations**

```go
// SearchTasks godoc
// @Summary      Search tasks
// @Description  Search tasks by keyword in title
// @Tags         tasks
// @Accept       json
// @Produce      json
// @Param        q  query  string  true  "Search keyword"
// @Success      200  {array}   domain.Task
// @Failure      400  {object}  ErrorResponse
// @Router       /tasks/search [get]
func (h *TaskHandler) SearchTasks(c *gin.Context) {
    keyword := c.Query("q")
    // ... your search logic ...
}
```

### **Step 2: Register the route**

```go
func (h *TaskHandler) RegisterRoutes(r *gin.Engine) {
    tasks := r.Group("/tasks")
    {
        tasks.GET("/search", h.SearchTasks)  // Add this line
        // ... other routes ...
    }
}
```

### **Step 3: Regenerate Swagger docs**

```bash
cd backend
~/go/bin/swag init -g cmd/daily-helper/main.go -o internal/adapters/docs
```

### **Step 4: Restart backend**

```bash
docker compose restart backend
```

### **Step 5: Check Swagger UI**

Visit http://localhost/api/swagger/index.html - your new endpoint appears!

---

## 🎨 Swagger UI Features

### **1. Try It Out Button**

- Click "Try it out" on any endpoint
- Fill in parameters
- Click "Execute"
- See real response from your API!

### **2. Models Section**

- Scroll down to see all your data structures
- Shows field types and examples
- Helps understand request/response formats

### **3. Schemas**

- Click "Schema" tab to see JSON structure
- Click "Example Value" to see sample data

### **4. Authorization** (for future when you add auth)

```go
// @Security BearerAuth
// Add above endpoints that need authentication
```

---

## 📦 Files Generated by Swagger

### **backend/internal/adapters/docs/**

```
docs/
├── docs.go          # Go package that registers Swagger data
├── swagger.json     # OpenAPI spec in JSON format
└── swagger.yaml     # OpenAPI spec in YAML format
```

**What each file does:**

1. **docs.go**

   - Go code that contains your API specification
   - Imported by main.go
   - Used by gin-swagger to render the UI

2. **swagger.json**

   - Standard OpenAPI 3.0 JSON format
   - Can be imported into other tools (Postman, Insomnia)
   - Machine-readable API specification

3. **swagger.yaml**
   - Same as swagger.json but in YAML format
   - More human-readable
   - Can be version controlled and reviewed

---

## 🚀 Common Commands

```bash
# Install swag CLI (one-time setup)
go install github.com/swaggo/swag/cmd/swag@latest

# Generate/update Swagger docs (run after code changes)
cd backend
~/go/bin/swag init -g cmd/daily-helper/main.go -o internal/adapters/docs

# Format Swagger annotations (clean up comments)
~/go/bin/swag fmt

# Validate without generating
~/go/bin/swag init --parseInternal=false --parseDependency=false
```

---

## 🎯 Best Practices

### **DO:**

✅ Add Swagger comments for all public endpoints
✅ Keep descriptions clear and concise
✅ Include all possible error responses
✅ Add examples to your models
✅ Regenerate docs after any API changes
✅ Group related endpoints with @Tags

### **DON'T:**

❌ Forget to regenerate docs after changes
❌ Write vague descriptions
❌ Skip error responses
❌ Use outdated example data
❌ Expose internal/private endpoints

---

## 🐛 Troubleshooting

### **Problem: Swagger UI shows empty**

**Cause:** Docs not generated or not imported
**Solution:**

```bash
# Regenerate
~/go/bin/swag init -g cmd/daily-helper/main.go -o internal/adapters/docs

# Check main.go has this import:
_ "github.com/PrinceM13/daily-helper/internal/adapters/docs"
```

### **Problem: Changes not showing**

**Cause:** Old docs cached
**Solution:**

```bash
# Delete old docs
rm -rf backend/internal/adapters/docs/*

# Regenerate
~/go/bin/swag init -g cmd/daily-helper/main.go -o internal/adapters/docs

# Restart backend
docker compose restart backend

# Hard refresh browser (Cmd+Shift+R on Mac)
```

### **Problem: "Parse error" when generating**

**Cause:** Syntax error in Swagger annotations
**Solution:**

- Check for typos in @Param, @Success, etc.
- Ensure all struct types exist
- Verify import paths are correct

### **Problem: Model not showing in Swagger**

**Cause:** Type not used in any @Param or @Success
**Solution:**

- Ensure at least one endpoint references the type
- Or manually add: `// @Description Task model`

---

## 📚 Further Reading

- **Swaggo GitHub:** https://github.com/swaggo/swag
- **OpenAPI Specification:** https://swagger.io/specification/
- **Gin-Swagger:** https://github.com/swaggo/gin-swagger
- **Example Project:** https://github.com/swaggo/swag/tree/master/example

---

## 🎉 Your Current Swagger Setup

You already have:

- ✅ All dependencies installed
- ✅ Swagger annotations in handlers
- ✅ Documentation generated
- ✅ Route configured in main.go
- ✅ Accessible via Caddy reverse proxy

**Access it at:** http://localhost/api/swagger/index.html

**Try it:**

1. Start your project: `docker compose up`
2. Open Swagger UI in browser
3. Click "Try it out" on GET /api/tasks
4. Click "Execute"
5. See your tasks! 🎊

---

**Remember:** Swagger is a powerful tool for:

- 📖 Documentation
- 🧪 Testing
- 🤝 Team collaboration
- 🔄 API versioning

Keep it updated and your team (and future you) will thank you! 🙌
