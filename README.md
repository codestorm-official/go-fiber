# Go Fiber

Simple starter project using [Fiber](https://github.com/gofiber/fiber) (v2).

## Features

- **Root endpoint**: `GET /` → returns a welcome JSON message.
- **Health endpoint**: `GET /health` → returns application status and uptime.
- **Status/ping endpoint**: `GET /status` → returns HTTP 200 OK.
- **Middleware**: built-in Fiber `logger` and `recover`.
- **Graceful shutdown** when receiving OS signals (CTRL+C, SIGTERM, etc).

## Getting Started

Make sure Go is installed (recommended Go 1.22+).

```bash
go mod tidy
go run main.go
```

By default the server runs at `http://localhost:3000`.

## Endpoints

- `GET /`
  - Example response:
    ```json
    {
      "message": "Welcome to Go Fiber Starter"
    }
    ```

- `GET /health`
  - Example response:
    ```json
    {
      "status": "ok",
      "uptime": "10s"
    }
    ```

- `GET /status`
  - Response is HTTP 200 with an empty body.


