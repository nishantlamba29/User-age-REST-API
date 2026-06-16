# User Age API

A RESTful API built with Go that manages users with their name and date of birth. The API calculates and returns a user's age dynamically.

## Tech Stack

- **[GoFiber](https://gofiber.io/)** — Fast HTTP framework (similar to Express.js for Node)
- **MySQL** — Relational database
- **[SQLC](https://sqlc.dev/)** — Generates type-safe Go code from SQL queries
- **[Uber Zap](https://github.com/uber-go/zap)** — Fast, structured logging
- **[go-playground/validator](https://github.com/go-playground/validator)** — Input validation

## Project Structure

```
user-age-api/
├── cmd/server/
│   └── main.go              # Entry point — wires everything together
├── config/
│   └── config.go            # Reads configuration from environment variables
├── db/
│   ├── migrations/          # SQL migration files
│   │   ├── 000001_create_users.up.sql
│   │   └── 000001_create_users.down.sql
│   ├── queries/
│   │   └── query.sql        # SQL queries used by SQLC
│   └── sqlc/                # Generated Go code (by SQLC)
│       ├── db.go
│       ├── models.go
│       └── query.sql.go
├── internal/
│   ├── handler/             # HTTP handlers (parse requests, send responses)
│   ├── service/             # Business logic (age calculation)
│   ├── repository/          # Database access (wraps SQLC)
│   ├── models/              # Request/response structs
│   ├── middleware/          # Request logging
│   ├── routes/              # Route definitions
│   └── logger/              # Zap logger setup
├── sqlc.yaml                # SQLC configuration
├── go.mod                   # Go module definition
└── README.md
```

## Architecture

```
HTTP Request → Fiber Router → Middleware (logging) → Handler → Service → Repository → SQLC → MySQL
```

Each layer has a single responsibility:
- **Handler**: Parses HTTP requests, validates input, sends responses
- **Service**: Contains business logic (e.g., age calculation)
- **Repository**: Talks to the database through SQLC
- **SQLC**: Converts SQL queries into type-safe Go functions

## Prerequisites

- **Go** 1.21 or later — [Download](https://go.dev/dl/)
- **MySQL** 8.0 or later — [Download](https://dev.mysql.com/downloads/)
- **SQLC** (optional, for regenerating DB code) — [Install](https://docs.sqlc.dev/en/latest/overview/install.html)

## Setup Instructions

### 1. Clone the Repository

```bash
git clone https://github.com/nishantlamba29/User-age-REST-API.git
cd User-age-REST-API
```

### 2. Create the MySQL Database

```sql
CREATE DATABASE userdb;
```

### 3. Run the Migration

```sql
-- Connect to your database and run:
USE userdb;

CREATE TABLE IF NOT EXISTS users (
    id   INT AUTO_INCREMENT PRIMARY KEY,
    name TEXT NOT NULL,
    dob  DATE NOT NULL
);
```

Or use the migration file:
```bash
mysql -u root -p userdb < db/migrations/000001_create_users.up.sql
```

### 4. Set Environment Variables

| Variable      | Default     | Description                |
|---------------|-------------|----------------------------|
| `DB_HOST`     | `localhost` | MySQL server host          |
| `DB_PORT`     | `3306`      | MySQL server port          |
| `DB_USER`     | `root`      | MySQL username             |
| `DB_PASSWORD` | (empty)     | MySQL password             |
| `DB_NAME`     | `userdb`    | MySQL database name        |
| `APP_PORT`    | `3000`      | Port the API listens on    |

**Windows (PowerShell):**
```powershell
$env:DB_USER = "root"
$env:DB_PASSWORD = "your_password"
$env:DB_NAME = "userdb"
```

**Linux/Mac:**
```bash
export DB_USER=root
export DB_PASSWORD=your_password
export DB_NAME=userdb
```

### 5. Install Dependencies & Run

```bash
go mod tidy
go run cmd/server/main.go
```

The server will start at `http://localhost:3000`.

## API Endpoints

### Create User

```bash
curl -X POST http://localhost:3000/users \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice", "dob": "1990-05-10"}'
```

**Response (201 Created):**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10"
}
```

### Get User by ID

```bash
curl http://localhost:3000/users/1
```

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "Alice",
  "dob": "1990-05-10",
  "age": 36
}
```

### List All Users

```bash
curl http://localhost:3000/users
```

**Response (200 OK):**
```json
[
  {
    "id": 1,
    "name": "Alice",
    "dob": "1990-05-10",
    "age": 36
  }
]
```

### Update User

```bash
curl -X PUT http://localhost:3000/users/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Alice Updated", "dob": "1991-03-15"}'
```

**Response (200 OK):**
```json
{
  "id": 1,
  "name": "Alice Updated",
  "dob": "1991-03-15"
}
```

### Delete User

```bash
curl -X DELETE http://localhost:3000/users/1
```

**Response: 204 No Content**
