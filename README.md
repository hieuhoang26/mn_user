# User CRUD

> A complete, production-ready REST API built with Go, Gin, GORM, MySQL, and JWT authentication.

---

## ⚡ Quick Start

```bash
# Start the server
go run main.go

# In another terminal, register a user
curl -X POST http://localhost:3000/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","email":"test@demo.com","password":"demo123","dob":"1990-05-15T00:00:00Z","avatar":"pic.png"}'

# Login to get token
curl -X POST http://localhost:3000/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@demo.com","password":"demo123"}'

# Use token to access protected endpoint
TOKEN="<token_from_login>"
curl -X GET "http://localhost:3000/v1/user/list" \
  -H "Authorization: Bearer $TOKEN"
```

---

## ✨ Features

- ✅ **User Registration** with password hashing (bcrypt)
- ✅ **User Login** with JWT token generation
- ✅ **CRUD Operations** on protected routes (GET, POST, PUT, DELETE)
- ✅ **JWT Authentication** with Bearer tokens
- ✅ **Pagination** support on list endpoints
- ✅ **Input Validation** (email, password, required fields)
- ✅ **Error Handling** with proper HTTP status codes
- ✅ **Soft Deletes** (records marked with deleted_at)
- ✅ **Database Integration** with GORM + MySQL
- ✅ **Middleware Pattern** for authentication
- ✅ **Type-Safe DTOs** for request/response

---

## 📊 API Endpoints

### Public (No Auth)

```
POST   /v1/auth/register      Create new user account
POST   /v1/auth/login         Get JWT token
```

### Protected (JWT Required)

```
GET    /v1/user/list          List all users (paginated)
GET    /v1/user/{id}          Get specific user
PUT    /v1/user/{id}          Update user
DELETE /v1/user/{id}          Delete user (soft)
```

### Health Check

```
GET    /health                Server health status
```

---

## 🔐 Security Features

- **Bcrypt Password Hashing** - Passwords hashed with bcrypt (DefaultCost)
- **JWT Tokens** - Signed with HMAC-SHA256, 24-hour expiry
- **Bearer Authentication** - Protected routes validate tokens
- **Password Protection** - Never exposed in API responses
- **Environment Secrets** - JWT_SECRET stored in .env
- **Soft Deletes** - GDPR-friendly deletion with timestamps

---

## 🛠️ Technology Stack

| Component            | Technology           |
| -------------------- | -------------------- |
| **Language**         | Go 1.21+             |
| **Web Framework**    | Gin Gonic            |
| **ORM**              | GORM                 |
| **Database**         | MySQL                |
| **Authentication**   | JWT (golang-jwt/jwt) |
| **Password Hashing** | Bcrypt               |

---

## 📁 Project Structure

```
DemoCRUD/
├── main.go                    # Entry point, server setup
├── go.mod                     # Go module & dependencies
├── .env                       # Configuration (DB, JWT_SECRET)
├── user.sql                   # Database schema
│
├── config/
│   └── db.go                  # GORM database initialization
│
├── model/
│   └── user.go                # User entity
│
├── controller/
│   └── controller.go          # HTTP handlers (CRUD + Login)
│
├── middleware/
│   └── jwt.go                 # JWT validation middleware
│
├── routes/
│   └── route.go               # API route registration
│
├── dto/
│   ├── request.go             # Request data structures
│   └── response.go            # Response structures & helpers
│
├── utils/
│   ├── hash.go                # Password hashing (bcrypt)
│   └── jwt.go                 # JWT token utilities
│
└── Documentation/
    ├── QUICKSTART.md          # 30-second setup
    ├── DEMO_TEST_GUIDE.md     # Complete API docs
    ├── ARCHITECTURE.md        # Design diagrams
    ├── COMPLETION_SUMMARY.md  # What's implemented
    └── CHANGES.md             # All changes made
```

---

## 🚀 Getting Started

### Prerequisites

- Go 1.21 or higher
- MySQL 5.7+
- Bash or Git Bash (for Windows)

### Installation

1. **Clone the repository**

   ```bash
   git clone <repository>
   cd DemoCRUD
   ```

2. **Install dependencies**

   ```bash
   go mod download
   go mod tidy
   ```

3. **Setup database**

   ```bash
   mysql -u root -p < user.sql
   ```

4. **Configure environment**

   ```bash
   # .env
   DB_DSN=root:12345678@tcp(127.0.0.1:3306)/mn_user?charset=utf8mb4&parseTime=True&loc=Local
   JWT_SECRET=your-secure-secret-key
   ```

5. **Run the server**

   ```bash
   go run main.go
   ```

   Server starts on `http://localhost:3000`

---

## 🧪 Testing

### Manual Testing

```bash
# 1. Register a user
curl -X POST http://localhost:3000/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name":"John Doe",
    "email":"john@example.com",
    "password":"securepass123",
    "dob":"1990-05-15T00:00:00Z",
    "avatar":"avatar.png"
  }'

# 2. Login and get token
TOKEN=$(curl -s -X POST http://localhost:3000/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"securepass123"}' \
  | grep -o '"token":"[^"]*' | cut -d'"' -f4)

# 3. Test protected endpoints
curl -X GET "http://localhost:3000/v1/user/list" \
  -H "Authorization: Bearer $TOKEN"

curl -X GET "http://localhost:3000/v1/user/1" \
  -H "Authorization: Bearer $TOKEN"

curl -X PUT "http://localhost:3000/v1/user/1" \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"John Updated"}'

curl -X DELETE "http://localhost:3000/v1/user/1" \
  -H "Authorization: Bearer $TOKEN"
```

### Automated Testing

```bash
# Build the project
go build ./...

# Run tests (when implemented)
go test ./...
```

---

## ⚙️ Configuration

### .env File

```properties
# Database Connection
DB_DSN=root:password@tcp(localhost:3306)/database?charset=utf8mb4&parseTime=True&loc=Local

# JWT Secret (CHANGE THIS IN PRODUCTION!)
JWT_SECRET=your-secure-secret-key-change-in-production
```

### Environment Variables

- `DB_DSN` - MySQL connection string
- `JWT_SECRET` - Secret key for signing JWT tokens
- `GIN_MODE` - Set to "release" for production

---

## 🔐 Security

### Passwords

- Hashed with bcrypt (DefaultCost = 10 rounds)
- Never stored in plaintext
- Never exposed in API responses
- Validated on login using constant-time comparison

### JWT Tokens

- Signed with HMAC-SHA256
- 24-hour expiry
- Validated on every protected endpoint
- Signature verified with JWT_SECRET

---

### Docker Deployment

```dockerfile
FROM golang:1.21-alpine
WORKDIR /app
COPY . .
RUN go build -o server .
CMD ["./server"]
```
