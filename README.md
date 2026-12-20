# Deplogram Test Projects

Sample applications for testing Deplogram deployments across multiple runtimes.

## Structure

```
test-projects/
├── php/           # PHP (index.php + composer.json)
├── node/          # Node.js (server.js + package.json)
├── go/            # Go (main.go + go.mod)
├── python/        # Python FastAPI (main.py + requirements.txt)
├── rust/          # Rust (src/main.rs + Cargo.toml + Dockerfile)
├── static/        # Static HTML site (index.html)
└── docker/        # Dockerfiles per language
    ├── Dockerfile          # Node.js container
    ├── php.Dockerfile      # PHP container
    ├── python.Dockerfile   # Python container
    └── go.Dockerfile       # Go container
```

## Supported Runtimes

| Directory | Runtime | Build Command | Start Command | Port |
|-----------|---------|---------------|---------------|------|
| `php/` | PHP 8.2 | composer install | `php -S 0.0.0.0:8080` | 8080 |
| `node/` | Node.js 22 | `npm install` | `node server.js` | 8080 |
| `go/` | Go 1.21 | `go build -o app` | `./app` | 8080 |
| `python/` | Python 3.11 | `pip install -r requirements.txt` | `uvicorn main:app --host 0.0.0.0 --port 8000` | 8000 |
| `rust/` | Rust 1.75 | `cargo build --release` | `./target/release/deplogram-test-rust` | 8080 |
| `static/` | Static | — | serve static files | — |
| `docker/` | Docker | `docker build` | `docker run` | EXPOSE |

## Deploying to Deplogram

1. Connect your GitHub repository in the Deplogram dashboard.
2. Select a project directory (e.g. `node/`, `go/`, `python/`).
3. Configure the build command, start command, and port per the table above.
4. Deploy.

## Testing

Each app returns a JSON response at its root path confirming the runtime is working:

- **Node.js**: `GET http://localhost:8080/` → `{"message":"Node.js Test App",...}`
- **Go**: `GET http://localhost:8080/` → `{"message":"Go Test App",...}`
- **Python**: `GET http://localhost:8000/` → `{"message":"Python Test App",...}`
- **PHP**: `GET http://localhost:8080/` → HTML page with PHP info
- **Static**: `GET http://localhost/` → `Static Test Site` HTML
