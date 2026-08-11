# Task Manager API — Authentication & Authorization

A Task Management REST API built with Go and Gin, extended with JWT-based
authentication and role-based access control.

## Setup

```
go mod init task_manager
go get github.com/gin-gonic/gin
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
go run main.go
```

Server runs on `http://localhost:8080`.

**Note:** the first account ever registered automatically becomes an
admin. Every account after that is a regular user, unless an admin
promotes them.

## Authentication flow

1. **Register** a new account with `POST /register`
2. **Login** with `POST /login` to receive a JWT token
3. Include that token in the `Authorization` header on every
   protected request:
   ```
   Authorization: Bearer <your-token-here>
   ```
4. Tokens expire after 24 hours — after that, log in again.

## Endpoints

### POST /register — public
Create a new account.

**Request body:**
```json
{ "username": "ruthy", "password": "supersecret" }
```
**Response:** `201 Created`
```json
{ "id": 1, "username": "ruthy", "role": "admin" }
```
(Role is `"admin"` only if this is the very first user registered.)

### POST /login — public
Authenticate and receive a JWT.

**Request body:**
```json
{ "username": "ruthy", "password": "supersecret" }
```
**Response:** `200 OK`
```json
{ "token": "eyJhbGciOiJIUzI1NiIs..." }
```

### POST /promote/:id — admin only
Promote another user to admin.

**Headers:** `Authorization: Bearer <admin-token>`
**Response:** `200 OK`
```json
{ "message": "user promoted to admin" }
```

### GET /tasks — any authenticated user
List all tasks.

**Headers:** `Authorization: Bearer <token>`

### GET /tasks/:id — any authenticated user
Get a single task.

**Headers:** `Authorization: Bearer <token>`

### POST /tasks — admin only
Create a task.

**Headers:** `Authorization: Bearer <admin-token>`
**Request body:**
```json
{ "title": "Buy groceries", "description": "Milk, eggs, bread", "due_date": "2026-08-10", "status": "pending" }
```

### PUT /tasks/:id — admin only
Update a task. Same body shape as create.

### DELETE /tasks/:id — admin only
Delete a task.

## Error responses

| Status | Meaning |
|--------|---------|
| 400 | Invalid input (bad ID, missing fields, malformed JSON) |
| 401 | Missing/invalid/expired token, or wrong login credentials |
| 403 | Valid token, but the user isn't an admin (for admin-only routes) |
| 404 | Task or user not found |

## Security notes

- Passwords are hashed with **bcrypt** before storage — the plain-text
  password is never saved anywhere.
- JWTs are signed (not encrypted) — never put secret data inside the
  token's claims, only identifying info like user ID, username, role.
- The JWT signing secret is currently hardcoded in
  `middleware/auth_middleware.go` for simplicity while learning. In a
  real deployment, move it to an environment variable, the same way
  `MONGODB_URI` was handled in the previous project.