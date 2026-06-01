# goboxd — Stage 1 scaffold

Minimal Stage 1 scaffold for running submitted code (Python/C++).

Quick start:

```bash
go test ./...
make build
./goboxd
```

Or build and run in Docker:

```bash
docker build -t goboxd .
docker run -p 8080:8080 goboxd
```

Endpoints:
- `GET /healthz` — health check
- `POST /run` — run code (see `internal/api/types.go` for schema)
