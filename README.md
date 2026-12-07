# Healthcare Service Finder

A web-based healthcare platform for discovering healthcare professionals and hospitals.

## Features
- User registration and JWT login
- Role-based access (User, Member, Admin)
- Member profiles and admin verification
- Professional document upload and admin review
- Healthcare professional search and filters
- Hospital listings and details
- Member ratings and reviews
- Public profiles for approved professionals

## Technology
- Backend: Go
- Frontend: HTML, CSS, JavaScript
- Database: MySQL
- Authentication: JWT

## Setup
1. Install Go and MySQL.
2. Create the database: CREATE DATABASE healthcare_db;
3. Import the schema: mysql -u root -p healthcare_db < database/schema.sql
4. Copy .env.example to .env in the project root.
5. Update .env with your MySQL credentials.
6. Open PowerShell in the backend directory and run:
   go mod download
   go run .

The application runs at http://localhost:8080.

## Tests
Run go test ./... from the backend directory.

## Security
- Never commit .env, passwords, tokens, or uploaded documents.
- Only approved member profiles are publicly visible.

## Team
- Habiba
- Lim
