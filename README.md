# Simple Chat App

A real-time chat application with React frontend, Go backend, and MySQL database.

## Features

- No authentication required - just enter your name
- Create new chat groups
- Join existing chat groups
- Send and receive messages in real-time
- Clean and modern UI

## Tech Stack

- **Frontend**: React
- **Backend**: Go with Gorilla Mux
- **Database**: MySQL (Docker)

## Prerequisites

- Docker and Docker Compose
- Go 1.21+
- Node.js 16+

## Setup Instructions

### 1. Start MySQL Database

```bash
docker-compose up -d
```

This will start MySQL on port 3306 with the initial schema and sample chat groups.

### 2. Start Backend Server

```bash
cd backend
go mod download
go run main.go
```

The server will start on `http://localhost:8080`

### 3. Start Frontend

```bash
cd frontend
npm install
npm start
```

The React app will open at `http://localhost:3000`

## API Endpoints

- `GET /api/groups` - Get all chat groups
- `POST /api/groups` - Create a new chat group
- `GET /api/groups/{groupId}/messages` - Get messages for a group
- `POST /api/groups/{groupId}/messages` - Send a message to a group

## Database Schema

### chat_groups
- id (INT, PRIMARY KEY)
- name (VARCHAR, UNIQUE)
- created_at (TIMESTAMP)

### messages
- id (INT, PRIMARY KEY)
- group_id (INT, FOREIGN KEY)
- user_name (VARCHAR)
- message (TEXT)
- created_at (TIMESTAMP)

## Usage

1. Enter your name on the login screen
2. Select an existing chat group or create a new one
3. Start chatting!

## Configuration

Database credentials can be modified in:
- `docker-compose.yml` - MySQL environment variables
- `backend/main.go` - Database connection string

## Stopping the Application

```bash
# Stop MySQL
docker-compose down

# Stop backend: Ctrl+C in the terminal
# Stop frontend: Ctrl+C in the terminal
```
