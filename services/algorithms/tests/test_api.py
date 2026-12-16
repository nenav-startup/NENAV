"""Unit and API tests for NENAV FastAPI algorithms service."""

from uuid import uuid4

from fastapi.testclient import TestClient

from app.main import app

client = TestClient(app)


def test_health_and_ready():
    for path in ("/health", "/ready"):
        resp = client.get(path, headers={"X-Request-ID": "req-123"})
        assert resp.status_code == 200
        assert resp.headers["X-Request-ID"] == "req-123"
        body = resp.json()
        assert body["status"] == "ok"
        assert body["service"] == "nenav-algorithms"


def test_rank_candidates_filters_and_orders():
    trade_id = uuid4()
    other_trade_id = uuid4()
    booking_id = uuid4()

    # Hyderabad city center
    cust_lat, cust_lon = 17.385044, 78.486671

    best_id = uuid4()
    second_id = uuid4()

    payload = {
        "booking_id": str(booking_id),
        "trade_id": str(trade_id),
        "customer_lat": cust_lat,
        "customer_lon": cust_lon,
        "max_radius_km": 15.0,
        "candidates": [
            {
                # Eligible, high rating + badges, very close
                "id": str(best_id),
                "trade_id": str(trade_id),
                "kyc_status": "verified",
                "experience_years": 6,
                "rating": 4.9,
                "total_reviews": 45,
                "total_jobs": 60,
                "is_available": True,
                "latitude": 17.3900,
                "longitude": 78.4880,
                "badge_police_verified": True,
                "badge_skill_certified": True,
                "badge_nenav_pro": True,
            },
            {
                # Eligible, lower rating and no badges
                "id": str(second_id),
                "trade_id": str(trade_id),
                "kyc_status": "verified",
                "experience_years": 2,
                "rating": 4.2,
                "total_reviews": 10,
                "total_jobs": 12,
                "is_available": True,
                "latitude": 17.4000,
                "longitude": 78.4900,
            },
            {
                # Excluded: unverified KYC
                "id": str(uuid4()),
                "trade_id": str(trade_id),
                "kyc_status": "pending",
                "experience_years": 10,
                "rating": 5.0,
                "total_reviews": 100,
                "total_jobs": 120,
                "is_available": True,
                "latitude": cust_lat,
                "longitude": cust_lon,
            },
            {
                # Excluded: unavailable
                "id": str(uuid4()),
                "trade_id": str(trade_id),
                "kyc_status": "verified",
                "experience_years": 5,
                "rating": 5.0,
                "total_reviews": 20,
                "total_jobs": 25,
                "is_available": False,
                "latitude": cust_lat,
                "longitude": cust_lon,
            },
            {
                # Excluded: different trade
                "id": str(uuid4()),
                "trade_id": str(other_trade_id),
                "kyc_status": "verified",
                "experience_years": 5,
                "rating": 5.0,
                "total_reviews": 20,
                "total_jobs": 25,
                "is_available": True,
                "latitude": cust_lat,
                "longitude": cust_lon,
            },
            {
                # Excluded: outside 15 km radius (~25 km away)
                "id": str(uuid4()),
                "trade_id": str(trade_id),
                "kyc_status": "verified",
                "experience_years": 5,
                "rating": 5.0,
                "total_reviews": 20,
                "total_jobs": 25,
                "is_available": True,
                "latitude": 17.6100,
                "longitude": 78.4866,
            },
        ],
    }

    resp = client.post("/internal/v1/matching/rank", json=payload)
    assert resp.status_code == 200
    body = resp.json()
    assert body["booking_id"] == str(booking_id)
    assert [item["prof_id"] for item in body["ranked"]] == [str(best_id), str(second_id)]
    assert body["ranked"][0]["breakdown"]["badge_bonus"] == 3.0


def test_pricing_estimate_standard_and_urgent():
    trade_id = str(uuid4())

    std_resp = client.post(
        "/internal/v1/pricing/estimate",
        json={
            "trade_id": trade_id,
            "base_price_paise": 50000,
            "distance_km": 5.0,
            "demand_factor": 1.2,
            "urgency": "standard",
        },
    )
    assert std_resp.status_code == 200
    std = std_resp.json()
    assert std["surge_multiplier"] == 1.2
    assert std["distance_fee_paise"] == 3000  # (5 - 3) km * 1500 paise/km
    assert std["urgency_fee_paise"] == 0
    assert std["estimated_price_paise"] == 63000

    urg_resp = client.post(
        "/internal/v1/pricing/estimate",
        json={
            "trade_id": trade_id,
            "base_price_paise": 50000,
            "distance_km": 5.0,
            "demand_factor": 1.2,
            "urgency": "urgent",
        },
    )
    assert urg_resp.status_code == 200
    urg = urg_resp.json()
    assert urg["urgency_fee_paise"] == 12000  # 20% of surged base (60000)
    assert urg["estimated_price_paise"] == 75000


def test_rank_rejects_invalid_coordinates_and_radius():
    base_payload = {
        "booking_id": str(uuid4()),
        "trade_id": str(uuid4()),
        "customer_lat": 17.385,
        "customer_lon": 78.486,
        "max_radius_km": 15.0,
        "candidates": [],
    }

    for invalid_patch in (
        {"customer_lat": 91.0},
        {"customer_lat": -91.0},
        {"customer_lon": 181.0},
        {"customer_lon": -181.0},
        {"max_radius_km": 0.0},
        {"max_radius_km": -5.0},
    ):
        resp = client.post(
            "/internal/v1/matching/rank",
            json={**base_payload, **invalid_patch},
        )
        assert resp.status_code == 422


def test_haversine_antipodal_coordinates():
    import math
    from app.scoring import EARTH_RADIUS_KM, haversine_km

    dist_eq = haversine_km(0.0, 0.0, 0.0, 180.0)
    assert math.isfinite(dist_eq)
    assert abs(dist_eq - math.pi * EARTH_RADIUS_KM) < 1e-6

    dist_poles = haversine_km(90.0, 0.0, -90.0, 0.0)
    assert math.isfinite(dist_poles)
    assert abs(dist_poles - math.pi * EARTH_RADIUS_KM) < 1e-6
