# Fix Database Connection Error

## Problem
```
password authentication failed for user "postgres"
```

## Solutions

### Option 1: Set Correct DATABASE_URL (Recommended)

**Windows PowerShell:**
```powershell
$env:DATABASE_URL="postgres://postgres:YOUR_ACTUAL_PASSWORD@localhost:5432/urbanreport?sslmode=disable"
go run ./cmd/server
```

**Windows CMD:**
```cmd
set DATABASE_URL=postgres://postgres:YOUR_ACTUAL_PASSWORD@localhost:5432/urbanreport?sslmode=disable
go run ./cmd/server
```

Replace `YOUR_ACTUAL_PASSWORD` with your PostgreSQL password.

### Option 2: Reset PostgreSQL Password

1. **Connect to PostgreSQL:**
   ```bash
   psql -U postgres
   ```

2. **Change password:**
   ```sql
   ALTER USER postgres PASSWORD 'password';
   \q
   ```

3. **Then run backend:**
   ```bash
   go run ./cmd/server
   ```

### Option 3: Create Database with Different User

1. **Connect as postgres:**
   ```bash
   psql -U postgres
   ```

2. **Create new user and database:**
   ```sql
   CREATE USER urbanreport_user WITH PASSWORD 'password';
   CREATE DATABASE urbanreport OWNER urbanreport_user;
   GRANT ALL PRIVILEGES ON DATABASE urbanreport TO urbanreport_user;
   \q
   ```

3. **Set DATABASE_URL:**
   ```powershell
   $env:DATABASE_URL="postgres://urbanreport_user:password@localhost:5432/urbanreport?sslmode=disable"
   go run ./cmd/server
   ```

### Option 4: Use Docker PostgreSQL (Easiest)

1. **Stop existing PostgreSQL (if running):**
   ```bash
   docker stop postgres
   docker rm postgres
   ```

2. **Start new PostgreSQL container:**
   ```bash
   docker run --name urbanreport-db -e POSTGRES_PASSWORD=password -e POSTGRES_DB=urbanreport -p 5432:5432 -d postgres
   ```

3. **Run backend (uses default connection string):**
   ```bash
   go run ./cmd/server
   ```

## Find Your PostgreSQL Password

If you forgot your PostgreSQL password:

1. **Check PostgreSQL config:**
   - Windows: `C:\Program Files\PostgreSQL\[version]\data\pg_hba.conf`
   - Look for authentication method

2. **Reset via Windows Service:**
   - Stop PostgreSQL service
   - Edit `pg_hba.conf` to use `trust` authentication temporarily
   - Start service, connect, change password
   - Revert `pg_hba.conf` changes

3. **Or use Docker (simplest):**
   ```bash
   docker run --name urbanreport-db -e POSTGRES_PASSWORD=password -e POSTGRES_DB=urbanreport -p 5432:5432 -d postgres
   ```

## Verify Connection

Test connection manually:
```bash
psql -U postgres -d urbanreport -h localhost
```

If it asks for password, enter your PostgreSQL password.

## Quick Fix Script

Create `run.ps1`:
```powershell
# Set your actual PostgreSQL password here
$env:DATABASE_URL="postgres://postgres:YOUR_PASSWORD@localhost:5432/urbanreport?sslmode=disable"
$env:JWT_SECRET="your-secret-key"
$env:PORT="8080"
go run ./cmd/server
```

Then run: `.\run.ps1`
