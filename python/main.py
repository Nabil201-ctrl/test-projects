from fastapi import FastAPI
import os
import datetime

app = FastAPI(title="Python Test App", version="1.0.0")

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


if __name__ == "__main__":
    import uvicorn

    port = int(os.getenv("PORT", "8000"))
    uvicorn.run(app, host="0.0.0.0", port=port)
