"""Pydantic v2 request and response schemas aligned with algorithms-internal.v1.yaml."""

from enum import Enum
from uuid import UUID

from pydantic import BaseModel, Field


class KYCStatus(str, Enum):
    PENDING = "pending"
    VERIFIED = "verified"
    REJECTED = "rejected"


class UrgencyLevel(str, Enum):
    STANDARD = "standard"
    URGENT = "urgent"


class HealthResponse(BaseModel):
    status: str
    service: str
    version: str


class CandidateProf(BaseModel):
    id: UUID
    trade_id: UUID
    kyc_status: KYCStatus
    experience_years: int = Field(ge=0)
    rating: float = Field(ge=0.0, le=5.0)
    total_reviews: int = Field(ge=0)
    total_jobs: int = Field(ge=0)
    is_available: bool
    latitude: float = Field(ge=-90.0, le=90.0, allow_inf_nan=False)
    longitude: float = Field(ge=-180.0, le=180.0, allow_inf_nan=False)
    badge_police_verified: bool = False
    badge_skill_certified: bool = False
    badge_nenav_pro: bool = False


class RankRequest(BaseModel):
    booking_id: UUID
    trade_id: UUID
    customer_lat: float = Field(ge=-90.0, le=90.0, allow_inf_nan=False)
    customer_lon: float = Field(ge=-180.0, le=180.0, allow_inf_nan=False)
    max_radius_km: float = Field(default=15.0, gt=0.0, allow_inf_nan=False)
    candidates: list[CandidateProf]


class ScoreBreakdown(BaseModel):
    rating_score: float
    distance_penalty: float
    experience_bonus: float
    badge_bonus: float


class RankedCandidate(BaseModel):
    prof_id: UUID
    distance_km: float
    score: float
    breakdown: ScoreBreakdown


class RankResponse(BaseModel):
    booking_id: UUID
    algorithm_version: str
    ranked: list[RankedCandidate]


class PricingEstimateRequest(BaseModel):
    trade_id: UUID
    base_price_paise: int = Field(ge=0)
    distance_km: float = Field(default=0.0, ge=0.0)
    demand_factor: float = Field(default=1.0, ge=0.5, le=3.0)
    urgency: UrgencyLevel = UrgencyLevel.STANDARD


class PricingEstimateResponse(BaseModel):
    estimated_price_paise: int
    surge_multiplier: float
    distance_fee_paise: int
    urgency_fee_paise: int
