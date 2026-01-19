# UrbanReport API - Backend Service

> **Empowering Communities Through Technology**  
> A robust, scalable REST API backend that powers UrbanReport, enabling citizens to report community issues and helping administrators manage and resolve them efficiently.

---

## 📖 The Story

Imagine a city where potholes get fixed faster, trash gets cleaned up promptly, and public facilities are maintained proactively. UrbanReport makes this vision a reality by bridging the gap between citizens and city administrators through a seamless, technology-driven reporting system.

**UrbanReport API** is the powerful engine behind this platform. Built with modern Go (Golang) and leveraging PostgreSQL, it provides secure, performant, and scalable REST APIs that handle everything from user authentication to issue management, photo uploads, and status tracking.

### Why UrbanReport?

- **🔐 Secure**: JWT-based authentication ensures only authorized users can access the system
- **⚡ Fast**: Built with Go for exceptional performance and low latency
- **📸 Rich Media**: Supports photo uploads with GPS location tagging for accurate issue reporting
- **👥 Role-Based Access**: Separate workflows for citizens and administrators
- **📊 Status Tracking**: Clear workflow from submission → review → resolution
- **🏗️ Scalable**: Clean architecture ready for production deployment

---

## 🎯 Key Features

### For Citizens
- **User Registration & Authentication**: Secure account creation and login
- **Issue Reporting**: Submit community issues with photos and GPS coordinates
- **Personal Dashboard**: View all your submitted reports and their status
- **Category Classification**: Organize issues by type (Road, Trash, Flood, Facility, etc.)

### For Administrators
- **Complete Issue Management**: View all community reports in one place
- **Status Updates**: Track and update issue resolution progress
- **User Management**: Oversee citizen accounts and permissions
- **Analytics Ready**: Structured data for reporting and analysis

### Technical Capabilities
- **RESTful API Design**: Clean, intuitive endpoints following industry best practices
- **File Upload Handling**: Secure storage and serving of issue photos
- **Database Migrations**: Automatic schema management with GORM
- **Input Validation**: Comprehensive validation to ensure data integrity
- **Error Handling**: Graceful error responses with meaningful messages

---

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    UrbanReport API                      │
├─────────────────────────────────────────────────────────┤
│                                                         │
│  ┌──────────────┐    ┌──────────────┐                 │
│  │   Routes     │───▶│  Handlers    │                 │
│  └──────────────┘    └──────────────┘                 │
│         │                   │                          │
│         │                   ▼                          │
│         │          ┌──────────────┐                   │
│         │          │   Services    │                   │
│         │          └──────────────┘                   │
│         │                   │                          │
│         │                   ▼                          │
│         │          ┌──────────────┐                   │
│         └─────────▶│ Repositories │                   │
│                    └──────────────┘                   │
│                            │                           │
│                            ▼                           │
│                    ┌──────────────┐                   │
│                    │  PostgreSQL  │                   │
│                    └──────────────┘                   │
│                                                         │
└─────────────────────────────────────────────────────────┘
```

**Clean Architecture Principles:**
- **Routes**: HTTP routing and middleware
- **Handlers**: Request/response handling
- **Services**: Business logic layer
- **Repositories**: Data access abstraction
- **Models**: Database entities

---

## 🚀 Quick Start

### Prerequisites

- **Go 1.20+** - [Download](https://golang.org/dl/)
- **PostgreSQL 12+** - [Download](https://www.postgresql.org/download/) or use Docker

### Installation & Setup

#### 1. Clone the Repository
```bash
git clone https://github.com/Malik0-0/urbanreport-api.git
cd urbanreport-api
```

#### 2. Set Up Database

**Option A: Using Docker (Recommended)**
```bash
docker run --name urbanreport-db \
  -e POSTGRES_PASSWORD=password \
  -e POSTGRES_DB=urbanreport \
  -p 5432:5432 \
  -d postgres:latest
```

**Option B: Local PostgreSQL**
```bash
createdb urbanreport
```

#### 3. Install Dependencies
```bash
go mod download
```

#### 4. Configure Environment (Optional)

Create a `.env` file or set environment variables:
```bash
export DATABASE_URL="postgres://postgres:password@localhost:5432/urbanreport?sslmode=disable"
export JWT_SECRET="your-secret-key-change-in-production"
export PORT="8080"
```

**Default values** are provided if environment variables are not set.

#### 5. Run the Server

**Using Go:**
```bash
go run ./cmd/server
```

**Using PowerShell (Windows):**
```powershell
.\run.ps1
```

**Using Batch (Windows):**
```cmd
run.bat
```

The server will start on `http://localhost:8080` by default.

#### 6. Seed Categories

After the first run, seed the default categories:

**Using SQL file:**
```bash
psql -U postgres -d urbanreport -f seed_categories.sql
```

**Or manually via SQL:**
```sql
INSERT INTO categories (id, name, created_at, updated_at) VALUES
(gen_random_uuid(), 'Road', NOW(), NOW()),
(gen_random_uuid(), 'Trash', NOW(), NOW()),
(gen_random_uuid(), 'Flood', NOW(), NOW()),
(gen_random_uuid(), 'Facility', NOW(), NOW());
```

---

## 📡 API Endpoints

### Authentication
| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| `POST` | `/auth/register` | Register a new user account | No |
| `POST` | `/auth/login` | Login and receive JWT token | No |

### Categories
| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| `GET` | `/categories` | List all available categories | Yes |

### Issues
| Method | Endpoint | Description | Auth Required | Role |
|--------|----------|-------------|---------------|------|
| `POST` | `/issues` | Create a new issue report | Yes | Citizen |
| `GET` | `/issues/me` | Get all issues created by current user | Yes | Citizen |
| `GET` | `/issues/:id` | Get issue details by ID | Yes | Any |
| `GET` | `/issues` | Get all issues (admin view) | Yes | Admin |
| `PUT` | `/issues/:id/status` | Update issue status | Yes | Admin |

### File Uploads
- Upload endpoint: `POST /issues` (multipart/form-data)
- Files are stored in `uploads/` directory
- Served at `/uploads/:filename`

---

## 🔐 Authentication

UrbanReport uses **JWT (JSON Web Tokens)** for authentication:

1. User registers/logs in via `/auth/register` or `/auth/login`
2. Server returns a JWT token
3. Client includes token in `Authorization: Bearer <token>` header
4. Middleware validates token on protected routes

### Example Request
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password123"}'
```

### Example Response
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "uuid",
    "name": "John Doe",
    "email": "user@example.com",
    "role": "citizen"
  }
}
```

---

## 🗄️ Database Schema

### Users
- `id` (UUID, Primary Key)
- `name` (String)
- `email` (String, Unique)
- `password_hash` (String)
- `role` (Enum: citizen/admin)
- `created_at`, `updated_at`, `deleted_at`

### Categories
- `id` (UUID, Primary Key)
- `name` (String)
- `created_at`, `updated_at`, `deleted_at`

### Issues
- `id` (UUID, Primary Key)
- `title` (String)
- `description` (Text)
- `category_id` (UUID, Foreign Key)
- `status` (Enum: submitted/in_review/resolved)
- `latitude` (Float64)
- `longitude` (Float64)
- `photo_url` (String)
- `created_by` (UUID, Foreign Key)
- `created_at`, `updated_at`, `deleted_at`

---

## 🐳 Docker Deployment

A `Dockerfile` is included for containerized deployment:

```bash
# Build image
docker build -t urbanreport-api .

# Run container
docker run -p 8080:8080 \
  -e DATABASE_URL="postgres://..." \
  -e JWT_SECRET="your-secret" \
  urbanreport-api
```

---

## 🧪 Testing

### Create Test Users

**Citizen Account:**
```bash
POST /auth/register
{
  "name": "John Citizen",
  "email": "citizen@example.com",
  "password": "password123"
}
```

**Admin Account:**
1. Register normally
2. Update role in database:
```sql
UPDATE users SET role = 'admin' WHERE email = 'admin@example.com';
```

---

## 📦 Dependencies

- **Gin** - HTTP web framework
- **GORM** - ORM for database operations
- **PostgreSQL Driver** - Database connectivity
- **JWT-Go** - JSON Web Token implementation
- **UUID** - Unique identifier generation

See `go.mod` for complete dependency list.

---

## 🔧 Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `DATABASE_URL` | PostgreSQL connection string | `postgres://postgres:password@localhost:5432/urbanreport?sslmode=disable` |
| `JWT_SECRET` | Secret key for JWT signing | `secret` |
| `PORT` | Server port | `8080` |

⚠️ **Important**: Change `JWT_SECRET` in production!

---

## 📚 Documentation

- **RUN_GUIDE.md** - Detailed setup instructions and troubleshooting
- **FIX_DATABASE.md** - Database migration and fix guides

---

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

---

## 📄 License

This project is part of the UrbanReport platform.

---

## 🌟 What's Next?

- [ ] API documentation with Swagger/OpenAPI
- [ ] Rate limiting and request throttling
- [ ] Email notifications for status updates
- [ ] Advanced filtering and search
- [ ] Analytics and reporting endpoints
- [ ] WebSocket support for real-time updates
- [ ] Image optimization and CDN integration

---

## 📞 Support

For issues, questions, or contributions, please open an issue on GitHub.

---

**Built with ❤️ using Go, Gin, and PostgreSQL**
