# DoseSpot API Wrapper

A thin REST API wrapper for DoseSpot built with Go and the Gin framework.

## Overview

This is a backend API wrapper that provides a clean interface to DoseSpot services. It is designed to be a simple, production-ready API layer with no frontend or UI components.

## Project Structure

```
dosespot-api/
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go        # Configuration management
│   ├── routes/
│   │   └── routes.go        # Route definitions
│   └── client/
│       └── dosespot_client.go  # DoseSpot API client
├── go.mod                    # Go module file
├── .env.example             # Example environment variables
└── README.md                # This file
```

## Getting Started

### Prerequisites

- Go 1.21 or higher

### Installation

1. Clone the repository
2. Install dependencies:
   ```bash
   go mod download
   ```

3. Copy the example environment file:
   ```bash
   cp .env.example .env
   ```

4. Run the server:
   ```bash
   go run cmd/server/main.go
   ```

The server will start on port 8080 by default.

## Configuration

Configuration is managed through environment variables. See `.env.example` for available options.

- `PORT`: Server port (default: 8080)
- `ENVIRONMENT`: Application environment (default: development)

## API Endpoints

### Health Check

- **GET** `/health`
  - Returns: `{ "status": "ok" }`
  - Status: 200 OK

## Development

This project uses the Gin web framework for routing and HTTP handling. The codebase is structured to be simple and maintainable while following Go best practices.

## License

[Add your license here]

