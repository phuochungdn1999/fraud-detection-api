from fastapi import FastAPI
from pydantic import BaseModel, Field

from .model import Scorer

app = FastAPI(title="fraud-scoring-ml")
scorer = Scorer()


class ScoreRequest(BaseModel):
    amount_cents: int = Field(ge=0)
    hour_of_day: int = Field(ge=0, le=23)
    merchant_cat: str
    distance_km: float = Field(ge=0)


class ScoreResponse(BaseModel):
    score: float
    decision: str


@app.get("/healthz")
def healthz() -> dict[str, str]:
    return {"status": "ok"}


@app.post("/score", response_model=ScoreResponse)
def score(req: ScoreRequest) -> ScoreResponse:
    anomaly, decision = scorer.score(
        req.amount_cents, req.hour_of_day, req.merchant_cat, req.distance_km,
    )
    return ScoreResponse(score=anomaly, decision=decision)
