from fastapi import FastAPI
import os
import datetime

APP_NAME = "deplogram-test-python"
APP_VERSION = "1.0.1"
BUILD_TIME = os.getenv("BUILD_TIMESTAMP", datetime.datetime.utcnow().isoformat() + "Z")
DEPLOY_ID = os.getenv("DEPLOY_ID")

app = FastAPI(title="Python Test App", version=APP_VERSION)

@app.get("/")
def read_root():
    return {
        "message": "Python Test App",
        "runtime": "Python",
        "framework": "FastAPI",
        "python_version": os.sys.version.split()[0],
        "timestamp": datetime.datetime.utcnow().isoformat() + "Z",
    }

@app.get("/health")
def health():
    return {"status": "ok"}

@app.get("/version")
def version():
    return {
        "name": APP_NAME,
        "version": APP_VERSION,
        "runtime": "Python",
        "framework": "FastAPI",
        "buildTime": BUILD_TIME,
        "deployId": DEPLOY_ID,
    }


if __name__ == "__main__":
    import uvicorn

    port = int(os.getenv("PORT", "8000"))
    uvicorn.run(app, host="0.0.0.0", port=port)
