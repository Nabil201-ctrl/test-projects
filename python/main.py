from fastapi import FastAPI, Request
from fastapi.responses import JSONResponse
import os
import datetime
import sys

APP_NAME = "deplogram-test-python"
APP_VERSION = "1.0.1"
RUNTIME = "Python"
BUILD_TIME = os.getenv("BUILD_TIMESTAMP", datetime.datetime.now(datetime.UTC).isoformat().replace("+00:00", "Z"))
DEPLOY_ID = os.getenv("DEPLOY_ID")

app = FastAPI(title="Python Test App", version=APP_VERSION)


def now():
    return datetime.datetime.now(datetime.UTC).isoformat().replace("+00:00", "Z")


def client_ip(request: Request):
    forwarded = request.headers.get("x-forwarded-for")
    if forwarded:
        return forwarded.split(",")[0].strip()
    real_ip = request.headers.get("x-real-ip")
    if real_ip:
        return real_ip
    if request.client and request.client.host:
        return request.client.host
    return "unknown"


@app.get("/")
async def read_root(request: Request):
    return {
        "message": "Python Test App",
        "runtime": RUNTIME,
        "framework": "FastAPI",
        "python_version": sys.version.split()[0],
        "path": request.url.path,
        "method": request.method,
        "timestamp": now(),
        "buildTime": BUILD_TIME,
        "deployId": DEPLOY_ID,
    }


@app.get("/health")
async def health():
    return {"status": "ok", "runtime": RUNTIME, "version": APP_VERSION, "timestamp": now()}


@app.get("/version")
async def version():
    return {
        "name": APP_NAME,
        "version": APP_VERSION,
        "runtime": RUNTIME,
        "framework": "FastAPI",
        "python_version": sys.version.split()[0],
        "buildTime": BUILD_TIME,
        "deployId": DEPLOY_ID,
    }


@app.api_route("/echo", methods=["GET", "POST"])
async def echo(request: Request):
    body = {}
    try:
        body = await request.json()
    except Exception:
        body = {}
    return {
        "method": request.method,
        "path": request.url.path,
        "query": dict(request.query_params),
        "headers": dict(request.headers),
        "body": body,
        "ip": client_ip(request),
    }


@app.get("/config")
async def config():
    info = {
        "port": os.getenv("PORT", "8000"),
        "env": os.getenv("PYTHON_ENV", os.getenv("ENV", "development")),
        "buildTimeSet": bool(BUILD_TIME),
        "deployIdSet": bool(DEPLOY_ID),
    }
    if BUILD_TIME:
        info["buildTime"] = BUILD_TIME
    if DEPLOY_ID:
        info["deployId"] = DEPLOY_ID
    return info


@app.get("/headers")
async def headers(request: Request):
    return {"headers": dict(request.headers), "ip": client_ip(request)}


@app.get("/ip")
async def ip(request: Request):
    return {"ip": client_ip(request)}


if __name__ == "__main__":
    import uvicorn

    port = int(os.getenv("PORT", "8000"))
    uvicorn.run(app, host="0.0.0.0", port=port)
