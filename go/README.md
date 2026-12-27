# Go deployment test API

A standard-library-only Go 1.21+ API for exercising a more realistic deployment:
concurrent CRUD, validation, search/pagination, middleware, metrics, and graceful
shutdown. No database or external service is required, and no artificial CPU
load or startup delay is added.

```sh
go test -race ./...
go build -o app
PORT=8080 ./app
```

In Deplogram, use root directory `go`, build command `go build -o app`, start
command `./app`, and health path `/ready` (or `/health`).

## Endpoints

The existing `/`, `/health`, `/live`, `/ready`, `/version`, `/config`, `/echo`,
`/headers`, `/ip`, and `/metrics` endpoints remain available.

| Method | Path | Purpose |
| --- | --- | --- |
| POST | `/api/tasks` | Create `{ "title": "...", "description": "..." }` |
| GET | `/api/tasks` | List tasks with `q`, `completed=true/false`, `limit`, `offset` |
| GET | `/api/tasks/{id}` | Read a task |
| PATCH | `/api/tasks/{id}` | Update `title`, `description`, or `completed` |
| DELETE | `/api/tasks/{id}` | Delete a task |
| GET | `/api/stats` | Task totals, capacity, version, uptime, persistence mode |

```sh
curl -H 'Content-Type: application/json' \
  -d '{"title":"Verify automatic deployment","description":"Push a new commit"}' \
  http://localhost:8080/api/tasks
curl 'http://localhost:8080/api/tasks?completed=false&limit=10'
curl http://localhost:8080/api/stats
```

This is an **unauthenticated demo**, not a production task service. All callers
share the same in-memory store. Do not put secrets or personal data into it.
Tasks reset on restart/redeployment; the store is capped at 1,000 tasks.
Requests are capped at 64 KiB, titles at 200 characters, descriptions at 2,000,
and list pages at 100 tasks.

Responses include request IDs. Metrics group task IDs into a single path label
to avoid unbounded metric-cardinality growth. Timeout responses use Go's
synchronized standard timeout handler rather than allowing competing writers.

After a GitHub push, check `/version` for application version `1.1.0` and verify
the deployment's commit SHA in Deplogram. This makes the change visible without
requiring changes to deployment environment variables.
