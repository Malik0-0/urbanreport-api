# UrbanReport Backend Run Script
# Update the password below to match your PostgreSQL password

# Set environment variables
$env:DATABASE_URL="postgres://postgres:%40Basori_120@localhost:5432/urbanreport?sslmode=disable"
$env:JWT_SECRET="secret"
$env:PORT="8080"

Write-Host "Starting UrbanReport Backend..." -ForegroundColor Green
Write-Host "DATABASE_URL: $env:DATABASE_URL" -ForegroundColor Yellow
Write-Host ""
Write-Host "If you get password authentication error, update the password in this script (run.ps1)" -ForegroundColor Cyan
Write-Host ""

# Run the server
go run ./cmd/server
