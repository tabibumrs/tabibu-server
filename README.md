# Tabibu Server

The main Go backend for the Tabibu healthcare platform.

Starting with a new server? Follow the [fresh installation guide](docs/fresh-install.md)
to set up the database, start the server, and create your first admin account.

---

## Requirements

- Go 1.25+
- PostgreSQL 14+
- RabbitMQ 3+ (optional; sqlite broker is the default) or Kafka 3+
- MinIO (optional; only for remote object storage) or AWS S3

For local development, Docker is the fastest way to run the external services:

```bash
# PostgreSQL
docker run -d --name pg -p 5432:5432 \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=tabibu \
  postgres:18

# MinIO (only needed when using minio storage)
docker run -d --name minio -p 9000:9000 \
  -e MINIO_ROOT_USER=minioadmin \
  -e MINIO_ROOT_PASSWORD=minioadmin \
  minio/minio server /data
```

---

## Installation

```bash
git clone <repo-url>
cd tabibu-server
go mod download
```

---

## Configuration

Copy the example env file and fill in the values:

```bash
cp .env.example .env
```

The minimum required value for a local run is `DB_URL`. All other variables fall back to sensible defaults that match the Docker commands above.

See [.env.example](.env.example) for the full list of variables.

---

## Running

```bash
go run .
```

The server starts on `http://localhost:8080` by default.

To change the port:

```bash
PORT=9090 go run .
```

---

## Building

```bash
go build -o tabibu .
./tabibu
```
