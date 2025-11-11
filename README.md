

# Golang Books API

A simple REST API for managing books built with Go and Chi router.

## Features

- CRUD operations for books (Create, Read, Update, Delete)
- Input validation
- Custom logger middleware with request tracking
- JSON responses
- In-memory data storage

## Prerequisites

- Go 1.20 or higher
- Git (for cloning the repository)

## Installation & Setup

1. Clone the repository
   ```bash
   git clone https://github.com/febriaricandra/golang-books-test.git
   cd golang-books-test
   ```

2. Install dependencies
   ```bash
   go mod tidy
   ```

3. Run the application
   ```bash
   go run *.go
   ```

4. The server will start on port 3000. You can access it at `http://localhost:3000`

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/api/books` | Get all books |
| POST | `/api/books` | Create a new book |
| GET | `/api/books/{id}` | Get a book by ID |
| PUT | `/api/books/{id}` | Update a book by ID |
| DELETE | `/api/books/{id}` | Delete a book by ID |

## Example Usage

### Get all books
```bash
curl http://localhost:3000/api/books
```

### Create a new book
```bash
curl -X POST http://localhost:3000/api/books \
  -H "Content-Type: application/json" \
  -d '{"id": "4", "title": "Clean Code", "author": "Robert C. Martin", "published_year": 2008}'
```

### Get a specific book
```bash
curl http://localhost:3000/api/books/1
```

### Update a book
```bash
curl -X PUT http://localhost:3000/api/books/1 \
  -H "Content-Type: application/json" \
  -d '{"id": "1", "title": "Updated Title", "author": "Updated Author", "published_year": 2023}'
```

### Delete a book
```bash
curl -X DELETE http://localhost:3000/api/books/1
```

## Project Structure

```
.
├── main.go           # Application entry point and server setup
├── book.go           # Book handlers (controllers)
├── models.go         # Data models and repository
├── middleware.go     # Custom middleware (logger)
├── validations.go    # Input validation functions
├── response.go       # Response helper functions
├── go.mod           # Go module file
└── README.md        # This file
```

## Custom Middleware

The application includes a custom logger middleware that logs:
- Request method
- Request path  
- Response status code
- Response time

Example log output:
```
[2025-11-11 12:11:31] GET / - Status: 200 - Response Time: 25.637µs
[2025-11-11 12:11:52] GET /api/books - Status: 200 - Response Time: 193.297µs
```