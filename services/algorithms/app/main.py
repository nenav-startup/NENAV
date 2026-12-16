"""FastAPI application entrypoint for NENAV internal algorithms service."""

from uuid import uuid4

from fastapi import FastAPI, Request

from app.config import settings
from app.schemas import (
    HealthResponse,
    PricingEstimateRequest,
    PricingEstimateResponse,
    RankRequest,
    RankResponse,
)
from app.scoring import estimate_price, rank_candidates

app = FastAPI(
    title="NENAV Algorithms Internal API",
    version=settings.version,
    docs_url="/docs",
    redoc_url=None,
)


@app.middleware("http")
async def request_id_middleware(request: Request, call_next):
    """Propagate X-Request-ID from the Go core gateway or generate one."""
    request_id = request.headers.get("X-Request-ID") or str(uuid4())
    response = await call_next(request)
    response.headers["X-Request-ID"] = request_id
    return response


@app.get("/health", response_model=HealthResponse, tags=["Health"])
async def health() -> HealthResponse:
    """Liveness probe."""
    return HealthResponse(
        status="ok",
        service=settings.service_name,
        version=settings.version,
    )


@app.get("/ready", response_model=HealthResponse, tags=["Health"])
async def ready() -> HealthResponse:
    """Readiness probe."""
    return HealthResponse(
        status="ok",
        service=settings.service_name,
        version=settings.version,
    )


@app.post("/internal/v1/matching/rank", response_model=RankResponse, tags=["Matching"])
async def rank(req: RankRequest) -> RankResponse:
    """Filter and rank candidate professionals for a booking."""
    ranked = rank_candidates(
        candidates=req.candidates,
        target_trade_id=req.trade_id,
        customer_lat=req.customer_lat,
        customer_lon=req.customer_lon,
        max_radius_km=req.max_radius_km,
    )
    return RankResponse(
        booking_id=req.booking_id,
        algorithm_version=settings.algorithm_version,
        ranked=ranked,
    )


@app.post(
    "/internal/v1/pricing/estimate",
    response_model=PricingEstimateResponse,
    tags=["Pricing"],
)
async def pricing_estimate(req: PricingEstimateRequest) -> PricingEstimateResponse:
    """Estimate dynamic booking price in paise."""
    return estimate_price(req)
