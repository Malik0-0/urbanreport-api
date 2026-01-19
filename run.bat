@echo off
REM UrbanReport Backend Run Script
REM Update the password below to match your PostgreSQL password

REM Set environment variables
set DATABASE_URL=postgres://postgres:password@localhost:5432/urbanreport?sslmode=disable
set JWT_SECRET=secret
set PORT=8080

echo Starting UrbanReport Backend...
echo DATABASE_URL: %DATABASE_URL%
echo.
echo If you get password authentication error, update the password in this script (run.bat)
echo.

REM Run the server
go run ./cmd/server
