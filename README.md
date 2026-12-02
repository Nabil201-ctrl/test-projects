# Test Projects

Two simple Node.js test projects in separate directories:

## 1. `node-swagger/`

Express API with Swagger (OpenAPI 3.0) documentation.

- **Port:** 3000
- **Swagger UI:** `http://localhost:3000/api-docs`
- **Endpoints:** `GET /`, `GET /health`, `POST /echo`

## 2. `node-env/`

Express app demonstrating `.env` configuration with `dotenv`.

- **Port:** 3001
- **Endpoints:** `GET /`, `GET /health`, `GET /config`

## Getting Started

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
