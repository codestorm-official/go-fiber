# Go Fiber Starter

Simple starter project using [Fiber](https://github.com/gofiber/fiber) (v3).

[![Deploy on Railway](https://railway.com/button.svg)](https://railway.com/deploy/go-fiber-1?referralCode=asepsp&utm_medium=integration&utm_source=template&utm_campaign=generic)

## Features

- **Root endpoint**: `GET /` → returns a welcome JSON message.
- **Health endpoint**: `GET /health` → returns application status and uptime.
- **Status/ping endpoint**: `GET /status` → returns HTTP 200 OK.
- **Middleware**: built-in Fiber `logger` and `recover`.
- **Graceful shutdown** when receiving OS signals (CTRL+C, SIGTERM, etc).

## Getting Started

Make sure Go is installed (recommended Go 1.25+).

```bash
go mod tidy
go run main.go
```

By default the server runs at `http://localhost:3000`.

### Configuration (.env)

You can configure the app using environment variables. A sample file is provided in `.env.example`.

- **`PORT`**: HTTP port where the server listens.
  - Default: `3000` (if `PORT` is not set).
  - Loaded from a local `.env` file (using `godotenv`) and/or process environment variables.

To use it locally:

```bash
cp .env.example .env
go run main.go
```

## Docker

Build the Docker image:

```bash
docker build -t go-fiber-starter .
```

Run the container with the same port on host and container:

```bash
docker run --rm -p 3000:3000 go-fiber-starter
```

Run the container with a different host port (e.g. host 8080 → container 3000) and a custom `PORT`:

```bash
docker run --rm -p 8080:8080 -e PORT=8080 go-fiber-starter
```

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


