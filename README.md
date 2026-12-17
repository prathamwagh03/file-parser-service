# File Parser Service

The API stores CSV uploads under `uploads/`, writes file metadata to PostgreSQL, and sends file IDs to the Redis `file-parser-queue`. Run the API and worker as separate processes.

## Local setup

1. Copy `.env.example` to `.env` if you want to configure Docker Compose.
2. Start local dependencies with `docker compose up -d`.
3. Set `DATABASE_URL`, `REDIS_URL`, and `UPLOAD_DIR` in the shell where the API or worker will run.
4. Start the API with `go run .`.
5. In another terminal, start the worker with `go run ./cmd/worker`.

The API and worker apply embedded `golang-migrate` PostgreSQL migrations at startup. The API listens on port `3000` by default. Configuration is read from `DATABASE_URL`, `REDIS_URL`, `PORT`, and `UPLOAD_DIR`. The defaults match the Compose configuration; set these environment variables in the shell when running the API or worker outside Compose with customized credentials. Existing databases initialized by the earlier custom runner are adopted at migration version 1, then receive subsequent migrations normally.

Example PowerShell setup for each terminal:

```powershell
$env:DATABASE_URL = "postgres://fileparser:fileparser@localhost:5432/file_parser?sslmode=disable"
$env:REDIS_URL = "redis://localhost:6379/0"
$env:UPLOAD_DIR = "uploads"
go run .
```

In the worker terminal, use the same environment variables and run `go run ./cmd/worker` instead.

## Endpoints

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/api/files/upload` | Upload one CSV using multipart field `file` |
| GET | `/api/files` | List non-deleted files |
| GET | `/api/files/:fileId` | Fetch file metadata |
| GET | `/api/files/:fileId/progress` | Fetch processing status and percentage |
| GET | `/api/files/:fileId/data` | Fetch processed rows (`limit` 1–500, `offset` >= 0) |

Uploaded file sizes are limited to 10 MiB. Processed data is stored as one JSON object per CSV row, with the CSV header names as keys. The first row is treated as the header.

## Migration commands

The migration SQL is embedded in the application and runs at startup. To run migrations separately, install the migrate CLI and run:

```powershell
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
$migrationDatabaseURL = "$env:DATABASE_URL&x-migrations-table=golang_migrations"
migrate -path internal/database/migrations -database "$migrationDatabaseURL" up
```

The application configures the migration table as `golang_migrations`; the CLI uses that same table via the URL parameter.

Inspect the migration version with:

```powershell
migrate -path internal/database/migrations -database "$migrationDatabaseURL" version
```

For a disposable local database, `migrate ... down 1` rolls back the latest migration. Review and back up data before applying a down migration outside local development.
