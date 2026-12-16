"""Deterministic worker matching/ranking and dynamic pricing algorithms."""

import math

from app.schemas import (
    CandidateProf,
    KYCStatus,
    PricingEstimateRequest,
    PricingEstimateResponse,
    RankedCandidate,
    ScoreBreakdown,
    UrgencyLevel,
)

EARTH_RADIUS_KM = 6371.0
FREE_DISTANCE_KM = 3.0
DISTANCE_FEE_PAISE_PER_KM = 1500  # INR 15/km beyond free radius
URGENT_SURCHARGE_RATE = 0.20


def haversine_km(lat1: float, lon1: float, lat2: float, lon2: float) -> float:
    """Calculate great-circle distance in kilometers between two coordinates."""
    d_lat = math.radians(lat2 - lat1)
    d_lon = math.radians(lon2 - lon1)
    r_lat1 = math.radians(lat1)
    r_lat2 = math.radians(lat2)

    a = (
        math.sin(d_lat / 2) ** 2
        + math.sin(d_lon / 2) ** 2 * math.cos(r_lat1) * math.cos(r_lat2)
    )
    a = max(0.0, min(1.0, a))
    c = 2 * math.atan2(math.sqrt(a), math.sqrt(1 - a))
    return EARTH_RADIUS_KM * c


def score_candidate(
    candidate: CandidateProf,
    distance_km: float,
) -> tuple[float, ScoreBreakdown]:
    """Compute weighted match score extending Go's baseline with trust-badge bonuses."""
    rating_score = round(candidate.rating * 10.0, 4)
    distance_penalty = round(distance_km * 0.5, 4)
    experience_bonus = round(candidate.experience_years * 0.2, 4)
    badge_bonus = round(
        (1.0 if candidate.badge_police_verified else 0.0)
        + (0.5 if candidate.badge_skill_certified else 0.0)
        + (1.5 if candidate.badge_nenav_pro else 0.0),
        4,
    )
    total = round(
        rating_score - distance_penalty + experience_bonus + badge_bonus,
        4,
    )
    return total, ScoreBreakdown(
        rating_score=rating_score,
        distance_penalty=distance_penalty,
        experience_bonus=experience_bonus,
        badge_bonus=badge_bonus,
    )


def rank_candidates(
    candidates: list[CandidateProf],
    target_trade_id,
    customer_lat: float,
    customer_lon: float,
    max_radius_km: float = 15.0,
) -> list[RankedCandidate]:
    """Filter eligible verified/available professionals within radius and sort by score."""
    radius = max_radius_km if max_radius_km > 0 else 15.0
    ranked: list[RankedCandidate] = []

    for prof in candidates:
        if prof.trade_id != target_trade_id:
            continue
        if not prof.is_available or prof.kyc_status != KYCStatus.VERIFIED:
            continue

        dist = round(
            haversine_km(customer_lat, customer_lon, prof.latitude, prof.longitude),
            2,
        )
        if dist > radius:
            continue

        total_score, breakdown = score_candidate(prof, dist)
        ranked.append(
            RankedCandidate(
                prof_id=prof.id,
                distance_km=dist,
                score=total_score,
                breakdown=breakdown,
            )
        )

    ranked.sort(key=lambda item: (-item.score, item.distance_km, str(item.prof_id)))
    return ranked


def estimate_price(req: PricingEstimateRequest) -> PricingEstimateResponse:
    """Estimate booking price in paise using demand multiplier, distance, and urgency."""
    surge_multiplier = round(max(0.8, min(req.demand_factor, 2.5)), 2)
    billable_km = max(0.0, req.distance_km - FREE_DISTANCE_KM)
    distance_fee_paise = int(round(billable_km * DISTANCE_FEE_PAISE_PER_KM))

    surged_base = int(round(req.base_price_paise * surge_multiplier))
    urgency_fee_paise = (
        int(round(surged_base * URGENT_SURCHARGE_RATE))
        if req.urgency == UrgencyLevel.URGENT
        else 0
    )
    estimated_price_paise = surged_base + distance_fee_paise + urgency_fee_paise

    return PricingEstimateResponse(
        estimated_price_paise=estimated_price_paise,
        surge_multiplier=surge_multiplier,
        distance_fee_paise=distance_fee_paise,
        urgency_fee_paise=urgency_fee_paise,
    )
