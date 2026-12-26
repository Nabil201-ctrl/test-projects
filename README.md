# Deplogram Test Projects

Sample applications for testing Deplogram deployments across multiple runtimes.

## Structure

```
test-projects/
├── node-swagger/     # Express API with Swagger (OpenAPI 3.0) - port 3000
├── node-env/         # Express app with .env config (dotenv) - port 3001
├── php/              # PHP (index.php + composer.json) - port 8080
├── node/             # Node.js (server.js + package.json) - port 8080
├── go/               # Go (main.go + go.mod) - port 8080
├── python/           # Python FastAPI (main.py + requirements.txt) - port 8000
├── rust/             # Rust (src/main.rs + Cargo.toml + Dockerfile) - port 8080
├── static/           # Static HTML site (index.html)
└── docker/           # Dockerfiles per language
    ├── Dockerfile          # Node.js container
    ├── php.Dockerfile      # PHP container
    ├── python.Dockerfile   # Python container
    └── go.Dockerfile       # Go container
```

## Supported Runtimes

| Directory | Runtime | Build Command | Start Command | Port |
|-----------|---------|---------------|---------------|------|
| `node-swagger/` | Node.js | `npm install` | `npm start` | 3000 |
| `node-env/` | Node.js | `npm install` | `npm start` | 3001 |
| `php/` | PHP 8.2 | composer install | `php -S 0.0.0.0:$PORT` | $PORT |
| `node/` | Node.js 22 | `npm install` | `node server.js` | 8080 |
| `go/` | Go 1.21 | `go build -o app` | `./app` | 8080 |
| `python/` | Python 3.11 | `pip install -r requirements.txt` | `uvicorn main:app --host 0.0.0.0 --port $PORT` | $PORT |
| `rust/` | Rust 1.75 | `cargo build --release` | `./target/release/deplogram-test-rust` | 8080 |
| `static/` | Static | — | serve static files | — |
| `docker/` | Docker | `docker build` | `docker run` | EXPOSE |

## Deploying to Deplogram

1. Connect your GitHub repository in the Deplogram dashboard.
2. Select a project directory (e.g. `node/`, `go/`, `python/`).
3. Configure the build command, start command, and port per the table above.
4. Deploy.

## Getting Started (existing Node.js projects)

```bash
# Project 1: node-swagger
cd node-swagger
npm install
npm start

# Project 2: node-env
cd node-env
npm install
npm start
```

## Testing

Each app returns a response at its root path confirming the runtime is working:

- **Node.js (swagger)**: `GET http://localhost:3000/` + Swagger UI at `/api-docs`
- **Node.js (env)**: `GET http://localhost:3001/` + `/config` endpoint
- **Node.js**: `GET http://localhost:8080/` → `{"message":"Node.js Test App",...}`
- **Go**: `GET http://localhost:8080/` → `{"message":"Go Test App",...}`
- **Python**: `GET http://localhost:8000/` → `{"message":"Python Test App",...}`
- **PHP**: `GET http://localhost:8080/` → JSON app info
- **Rust**: `GET http://localhost:8080/` → `{"message":"Rust Test App",...}`
- **Static**: `GET http://localhost/` → `Static Test Site` HTML

### Broad service endpoints (all dynamic runtimes)

Every Go, Node.js, Python, PHP, and Rust app exposes the same set of endpoints for cross-runtime testing:

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/` | GET | App info: message, runtime, version, path, method, timestamp, buildTime, deployId |
| `/health` | GET | Health check: `{status, runtime, version, timestamp}` |
| `/version` | GET | Deploy stamp: `{name, version, runtime, buildTime, deployId}` |
| `/echo` | GET/POST | Echoes request: method, path, query, headers, body, ip |
| `/config` | GET | Sanitized config: port, env, buildTimeSet, deployIdSet, buildTime, deployId |
| `/headers` | GET | Request headers + client ip |
| `/ip` | GET | Client ip: `{ip}` |

The `buildTime` is injected at build time via the `BUILD_TIMESTAMP` build arg/env (see `docker/` Dockerfiles) or `-ldflags` for Go, and can be overridden by Deplogram at deploy time. The `deployId` comes from the `DEPLOY_ID` environment variable.

## Verifying auto-redeploy

Every app exposes a `GET /version` endpoint (PHP: `/?version`) that returns a deploy-specific stamp:

```json
{
  "name": "deplogram-test-node",
  "version": "1.0.1",
  "runtime": "Node.js",
  "buildTime": "2026-12-23T07:20:00.000Z",
  "deployId": null
}
```

Use it to confirm an auto-redeploy happened:

1. Deploy the project and record `GET /version` (note `buildTime`, `deployId`, `version`).
2. Push a code change to trigger Deplogram's auto-redeploy.
3. Fetch `GET /version` again after redeploy.
4. If `buildTime`/`deployId`/`version` changed, the auto-redeploy succeeded.

The `buildTime` is injected at build time via the `BUILD_TIMESTAMP` build arg (see `docker/` Dockerfiles) and can be overridden by Deplogram at deploy time. The `deployId` comes from the `DEPLOY_ID` environment variable.
