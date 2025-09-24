# Simple Fiber Project

A minimal Go Fiber web application.

## Structure

```
.
├── cmd/
│   └── main.go        # Main application entry point
├── handlers/          # HTTP handlers (to be added)
├── routes/            # Route definitions (to be added)
├── go.mod
├── go.sum
└── README.md
```

## Installation

```bash
go mod download
```

## Run

```bash
go run cmd/main.go
```

Server will start on http://localhost:3000

## Endpoints

- `GET /health` - Health check
- `GET /api/hello` - Hello World API