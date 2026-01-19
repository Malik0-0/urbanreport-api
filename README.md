# UrbanReport Backend

Golang REST API backend for UrbanReport community issue reporting platform.

## Quick Start

### Prerequisites
- Go 1.20+
- PostgreSQL 12+

### Run Locally

1. **Start PostgreSQL:**
   ```bash
   # Using Docker (recommended):
   docker run --name urbanreport-db -e POSTGRES_PASSWORD=password -e POSTGRES_DB=urbanreport -p 5432:5432 -d postgres
   ```

2. **Install dependencies:**
   ```bash
   go mod download
   ```

3. **Run the server:**
   ```bash
   go run ./cmd/server
   ```

   Server will start on `http://localhost:8080` by default.

### Environment Variables (Optional)

Default values are provided, but you can override:

- `DATABASE_URL` - PostgreSQL connection string (default: `postgres://postgres:password@localhost:5432/urbanreport?sslmode=disable`)
- `JWT_SECRET` - Secret key for JWT tokens (default: `secret`)
- `PORT` - Server port (default: `8080`)

### Seed Categories

After first run, seed categories:
```bash
psql -U postgres -d urbanreport -f seed_categories.sql
```

Or manually:
```sql
INSERT INTO categories (id, name, created_at, updated_at) VALUES
(gen_random_uuid(), 'Road', NOW(), NOW()),
(gen_random_uuid(), 'Trash', NOW(), NOW()),
(gen_random_uuid(), 'Flood', NOW(), NOW()),
(gen_random_uuid(), 'Facility', NOW(), NOW());
```

## API Endpoints

- `POST /auth/register` - Register user
- `POST /auth/login` - Login user
- `GET /categories` - List categories (auth required)
- `POST /issues` - Create issue (auth required)
- `GET /issues/me` - Get my issues (auth required)
- `GET /issues/:id` - Get issue by ID (auth required)
- `GET /issues` - Get all issues (admin only)
- `PUT /issues/:id/status` - Update status (admin only)

## File Uploads

Uploads are stored in the `uploads/` directory and served at `/uploads`.

## Documentation

See `RUN_GUIDE.md` for detailed setup instructions and troubleshooting.
