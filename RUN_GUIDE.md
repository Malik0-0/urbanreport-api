# Backend Run Guide

## Prerequisites

1. **Go** (version 1.20 or higher)
   - Download from: https://go.dev/dl/
   - Verify installation: `go version`

2. **PostgreSQL** (version 12 or higher)
   - Download from: https://www.postgresql.org/download/
   - Or use Docker: `docker run --name postgres -e POSTGRES_PASSWORD=password -p 5432:5432 -d postgres`

## Quick Start

### Option 1: Using Default Configuration (Easiest)

1. **Start PostgreSQL:**
   ```bash
   # If using Docker:
   docker run --name urbanreport-db -e POSTGRES_PASSWORD=password -e POSTGRES_DB=urbanreport -p 5432:5432 -d postgres
   
   # Or use your existing PostgreSQL installation
   ```

2. **Navigate to Backend directory:**
   ```bash
   cd Solo-Project-4/UrbanReport/Backend
   ```

3. **Install dependencies:**
   ```bash
   go mod download
   ```

4. **Run the server:**
   ```bash
   go run ./cmd/server
   ```

   The server will:
   - Connect to PostgreSQL at `localhost:5432`
   - Auto-create database tables
   - Start on port `8080`
   - Use default JWT secret

### Option 2: Using Environment Variables

1. **Set environment variables:**
   
   **Windows (PowerShell):**
   ```powershell
   $env:DATABASE_URL="postgres://postgres:password@localhost:5432/urbanreport?sslmode=disable"
   $env:JWT_SECRET="your-secret-key-here"
   $env:PORT="8080"
   ```
   
   **Windows (CMD):**
   ```cmd
   set DATABASE_URL=postgres://postgres:password@localhost:5432/urbanreport?sslmode=disable
   set JWT_SECRET=your-secret-key-here
   set PORT=8080
   ```
   
   **Linux/Mac:**
   ```bash
   export DATABASE_URL="postgres://postgres:password@localhost:5432/urbanreport?sslmode=disable"
   export JWT_SECRET="your-secret-key-here"
   export PORT="8080"
   ```

2. **Run the server:**
   ```bash
   go run ./cmd/server
   ```

## Database Setup

### Create Database Manually (if needed)

1. **Connect to PostgreSQL:**
   ```bash
   psql -U postgres
   ```

2. **Create database:**
   ```sql
   CREATE DATABASE urbanreport;
   \q
   ```

3. **The app will auto-create tables on first run**

### Database Connection String Format

```
postgres://[username]:[password]@[host]:[port]/[database]?sslmode=disable
```

Examples:
- Local: `postgres://postgres:password@localhost:5432/urbanreport?sslmode=disable`
- Docker: `postgres://postgres:password@localhost:5432/urbanreport?sslmode=disable`
- Remote: `postgres://user:pass@example.com:5432/urbanreport?sslmode=disable`

## Seeding Categories (Optional)

The app needs categories to work. You can add them manually:

1. **Connect to database:**
   ```bash
   psql -U postgres -d urbanreport
   ```

2. **Insert categories:**
   ```sql
   INSERT INTO categories (id, name, created_at, updated_at) VALUES
   (gen_random_uuid(), 'Road', NOW(), NOW()),
   (gen_random_uuid(), 'Trash', NOW(), NOW()),
   (gen_random_uuid(), 'Flood', NOW(), NOW()),
   (gen_random_uuid(), 'Facility', NOW(), NOW());
   ```

   Or using UUIDs:
   ```sql
   INSERT INTO categories (id, name, created_at, updated_at) VALUES
   ('550e8400-e29b-41d4-a716-446655440001', 'Road', NOW(), NOW()),
   ('550e8400-e29b-41d4-a716-446655440002', 'Trash', NOW(), NOW()),
   ('550e8400-e29b-41d4-a716-446655440003', 'Flood', NOW(), NOW()),
   ('550e8400-e29b-41d4-a716-446655440004', 'Facility', NOW(), NOW());
   ```

## Verify Server is Running

1. **Check server logs:**
   You should see:
   ```
   listening on :8080
   ```

2. **Test API endpoint:**
   ```bash
   curl http://localhost:8080/categories
   ```
   
   Or open in browser: `http://localhost:8080/categories`

## API Endpoints

Once running, the API will be available at `http://localhost:8080`:

- `POST /auth/register` - Register new user
- `POST /auth/login` - Login user
- `GET /categories` - List categories (requires auth)
- `POST /issues` - Create issue (requires auth)
- `GET /issues/me` - Get my issues (requires auth)
- `GET /issues/:id` - Get issue by ID (requires auth)
- `GET /issues` - Get all issues (admin only)
- `PUT /issues/:id/status` - Update issue status (admin only)

## Troubleshooting

### Database Connection Error
```
failed to connect database: ...
```

**Solutions:**
- Check PostgreSQL is running: `pg_isready` or `docker ps`
- Verify connection string format
- Check database exists: `psql -U postgres -l`
- Verify username/password are correct

### Port Already in Use
```
bind: address already in use
```

**Solutions:**
- Change PORT environment variable: `export PORT=8081`
- Or kill the process using port 8080:
  - Windows: `netstat -ano | findstr :8080` then `taskkill /PID <pid> /F`
  - Linux/Mac: `lsof -ti:8080 | xargs kill`

### Missing Dependencies
```
package ... not found
```

**Solution:**
```bash
go mod download
go mod tidy
```

### Tables Not Created
- Check database connection
- Check logs for migration errors
- Manually verify tables: `psql -U postgres -d urbanreport -c "\dt"`

## Development Tips

1. **Auto-reload (using air):**
   ```bash
   go install github.com/cosmtrek/air@latest
   air
   ```

2. **Build binary:**
   ```bash
   go build -o urbanreport ./cmd/server
   ./urbanreport
   ```

3. **View logs:**
   Server logs will show:
   - Database connection status
   - Migration status
   - Server start confirmation
   - Request logs (if enabled)

## Next Steps

Once backend is running:
1. Update Flutter app's `baseUrl` in `api_service.dart`
2. Run Flutter app: `flutter run`
3. Test the full flow!
