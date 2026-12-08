"""API HTTP internal untuk permintaan cepat dari backend Go."""

from fastapi import FastAPI

app = FastAPI(title="sentimen-properti ml-api")


@app.get("/health")
def health() -> dict[str, str]:
    return {"status": "ok"}
