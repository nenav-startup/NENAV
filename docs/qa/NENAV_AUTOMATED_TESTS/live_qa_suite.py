#!/usr/bin/env python3
"""
NENAV Live API, Security, Concurrency & Performance QA Suite
Runs against live Go Core (:8080) and Python Algorithms (:8001).
"""
import concurrent.futures
import hashlib
import hmac
import json
import statistics
import time
import urllib.error
import urllib.request
import uuid

API = "http://127.0.0.1:8080"
ALGO = "http://127.0.0.1:8001"

results = []

def req(method, url, body=None, headers=None, timeout=5.0):
    hdrs = {"Accept": "application/json"}
    if body is not None:
        if isinstance(body, (dict, list)):
            data = json.dumps(body).encode("utf-8")
            hdrs["Content-Type"] = "application/json"
        else:
            data = body.encode("utf-8") if isinstance(body, str) else body
    else:
        data = None
    if headers:
        hdrs.update(headers)
    r = urllib.request.Request(url, data=data, headers=hdrs, method=method)
    t0 = time.perf_counter()
    try:
        with urllib.request.urlopen(r, timeout=timeout) as resp:
            raw = resp.read().decode("utf-8", errors="replace")
            ms = (time.perf_counter() - t0) * 1000.0
            try:
                parsed = json.loads(raw)
            except Exception:
                parsed = raw
            return resp.status, parsed, ms
    except urllib.error.HTTPError as e:
        raw = e.read().decode("utf-8", errors="replace")
        ms = (time.perf_counter() - t0) * 1000.0
        try:
            parsed = json.loads(raw)
        except Exception:
            parsed = raw
        return e.code, parsed, ms

def record(test_id, category, endpoint, status_code, expected_codes, ok, latency_ms, detail=""):
    results.append({
        "test_id": test_id,
        "category": category,
        "endpoint": endpoint,
        "http_status": status_code,
        "expected": expected_codes,
        "status": "PASS" if ok else "FAIL",
        "latency_ms": round(latency_ms, 2),
        "detail": detail[:220],
    })

def auth_phone(phone):
    sc, d, ms = req("POST", f"{API}/api/v1/auth/otp/send", {"phone": phone, "country_code": "+91", "purpose": "login"})
    code = (d.get("data") or {}).get("code", "") if isinstance(d, dict) else ""
    sc2, d2, ms2 = req("POST", f"{API}/api/v1/auth/otp/verify", {"phone": phone, "country_code": "+91", "code": code})
    data2 = d2.get("data") or {} if isinstance(d2, dict) else {}
    return data2.get("token", ""), (data2.get("user") or {}).get("id", ""), ms + ms2

def main():
    # 1. Infrastructure & Algorithms Health
    for tid, url, exp in [
        ("API-INF-01", f"{API}/health", [200]),
        ("API-INF-02", f"{API}/live", [200]),
        ("API-INF-03", f"{API}/ready", [200, 503]),
        ("API-INF-04", f"{API}/metrics", [200]),
        ("API-INF-05", f"{API}/api/v1/", [200]),
        ("ALGO-01", f"{ALGO}/health", [200]),
        ("ALGO-02", f"{ALGO}/ready", [200]),
    ]:
        sc, d, ms = req("GET", url)
        record(tid, "Infra/Health", url, sc, exp, sc in exp, ms, str(d)[:120])

    # 2. Algorithms Ranking & Pricing
    sc, d, ms = req("POST", f"{ALGO}/internal/v1/pricing/estimate", {
        "trade_id": "10000000-0000-0000-0000-000000000001",
        "base_price_paise": 99600,
        "distance_km": 3.5,
        "demand_factor": 1.2,
        "urgency": "standard",
    })
    record("ALGO-03", "Algorithms", "/internal/v1/pricing/estimate", sc, [200], sc == 200 and "estimated_price_paise" in str(d), ms, str(d)[:120])

    # 3. Auth & Security Negative Tests
    sc, d, ms = req("POST", f"{API}/api/v1/auth/otp/verify", {"phone": "9999900001", "country_code": "+91", "code": "123456"})
    record("SEC-OTP-01", "Security/Auth", "POST /auth/otp/verify (hardcoded 123456)", sc, [400, 401], sc in (400, 401), ms, "Hardcoded OTP rejected")

    sc, d, ms = req("GET", f"{API}/api/v1/bookings")
    record("SEC-AUTH-01", "Security/Auth", "GET /bookings (unauth)", sc, [401], sc == 401, ms)

    sc, d, ms = req("GET", f"{API}/api/v1/admin/metrics")
    record("SEC-AUTH-02", "Security/RBAC", "GET /admin/metrics (unauth)", sc, [401], sc == 401, ms)

    # Authenticate two distinct customers
    cust1_tok, cust1_id, ms_a1 = auth_phone("9800000001")
    record("API-AUTH-01", "Auth", "OTP send+verify cust1", 200 if cust1_tok else 500, [200], bool(cust1_tok), ms_a1)
    cust2_tok, cust2_id, _ = auth_phone("9800000002")

    # Non-admin RBAC checks
    for tid, path in [
        ("SEC-RBAC-01", "/api/v1/admin/metrics"),
        ("SEC-RBAC-02", "/api/v1/admin/bookings"),
        ("SEC-RBAC-03", "/api/v1/admin/payouts"),
        ("SEC-RBAC-04", "/api/v1/admin/audit-logs"),
        ("SEC-RBAC-05", "/api/v1/ops/bookings/stuck"),
    ]:
        sc, d, ms = req("GET", f"{API}{path}", headers={"Authorization": f"Bearer {cust1_tok}"})
        record(tid, "Security/RBAC", f"GET {path} (customer token)", sc, [403], sc == 403, ms)

    # Public profs privacy masking
    sc, d, ms = req("GET", f"{API}/api/v1/profs")
    profs = (d.get("data") or []) if isinstance(d, dict) else []
    masked_ok = sc == 200 and len(profs) > 0 and ("*" in str(profs[0].get("phone", "")) or "X" in str(profs[0].get("phone", "")))
    record("SEC-PRIV-01", "Privacy", "GET /profs (phone masked)", sc, [200], masked_ok, ms, f"sample_phone={profs[0].get('phone') if profs else 'none'}")

    # Quote + Booking Creation + IDOR check
    trade_id = "10000000-0000-0000-0000-000000000001"
    sc, qd, ms = req("POST", f"{API}/api/v1/bookings/quote", {"trade_id": trade_id, "hours": 2, "worker_count": 1, "duration_type": "hourly"}, {"Authorization": f"Bearer {cust1_tok}"})
    record("API-BOOK-01", "Bookings", "POST /bookings/quote", sc, [200], sc == 200 and (qd.get("data") or {}).get("total_amount", 0) > 0, ms)

    sc, bd, ms = req("POST", f"{API}/api/v1/bookings", {
        "trade_id": trade_id,
        "scheduled_date": "2026-12-10",
        "time_slot": "10:00",
        "duration_type": "hourly",
        "hours": 2,
        "worker_count": 1,
        "address_line": "Hitec City, Hyderabad",
        "payment_method": "upi",
    }, {"Authorization": f"Bearer {cust1_tok}"})
    b_id = (bd.get("data") or {}).get("id", "") if isinstance(bd, dict) else ""
    record("API-BOOK-02", "Bookings", "POST /bookings (UPI)", sc, [201], sc == 201 and bool(b_id), ms)

    # IDOR: cust2 tries to read and cancel cust1's booking
    sc, _, ms = req("GET", f"{API}/api/v1/bookings/{b_id}", headers={"Authorization": f"Bearer {cust2_tok}"})
    record("SEC-IDOR-01", "Security/IDOR", "GET /bookings/:id (cross-customer)", sc, [403], sc == 403, ms)
    sc, _, ms = req("POST", f"{API}/api/v1/bookings/{b_id}/cancel", {"reason": "idor"}, {"Authorization": f"Bearer {cust2_tok}"})
    record("SEC-IDOR-02", "Security/IDOR", "POST /bookings/:id/cancel (cross-customer)", sc, [403], sc == 403, ms)

    # Webhook signature rejection
    sc, _, ms = req("POST", f"{API}/api/v1/payments/webhook", {"event": "payment.captured"}, {"X-Razorpay-Signature": "deadbeef"})
    record("SEC-PAY-01", "Security/Payments", "POST /payments/webhook (bad signature)", sc, [401], sc == 401, ms)

    # WorkPass create -> list -> cancel
    sc, wpd, ms = req("POST", f"{API}/api/v1/workpasses", {"plan_type": "weekly"}, {"Authorization": f"Bearer {cust1_tok}"})
    wp_id = ((wpd.get("data") or {}).get("workpass") or {}).get("id", "") if isinstance(wpd, dict) else ""
    record("API-WP-01", "WorkPass", "POST /workpasses (weekly)", sc, [201], sc == 201 and bool(wp_id), ms)
    sc, _, ms = req("GET", f"{API}/api/v1/workpasses", headers={"Authorization": f"Bearer {cust1_tok}"})
    record("API-WP-02", "WorkPass", "GET /workpasses", sc, [200], sc == 200, ms)
    sc, _, ms = req("POST", f"{API}/api/v1/workpasses/{wp_id}/cancel", {}, {"Authorization": f"Bearer {cust1_tok}"})
    record("API-WP-03", "WorkPass", "POST /workpasses/:id/cancel", sc, [200], sc == 200, ms)

    # DPDP Consent & DSR
    sc, _, ms = req("POST", f"{API}/api/v1/privacy/consents", {"purpose": "precise_location", "status": "granted", "notice_version": "v1.0"}, {"Authorization": f"Bearer {cust1_tok}"})
    record("API-PRIV-01", "DPDP Privacy", "POST /privacy/consents", sc, [200, 201], sc in (200, 201), ms)
    sc, _, ms = req("GET", f"{API}/api/v1/privacy/consents", headers={"Authorization": f"Bearer {cust1_tok}"})
    record("API-PRIV-02", "DPDP Privacy", "GET /privacy/consents", sc, [200], sc == 200, ms)
    sc, _, ms = req("GET", f"{API}/api/v1/privacy/dsr", headers={"Authorization": f"Bearer {cust1_tok}"})
    record("API-PRIV-03", "DPDP Privacy", "GET /privacy/dsr", sc, [200], sc == 200, ms)
    sc, _, ms = req("GET", f"{API}/api/v1/privacy/grievances", headers={"Authorization": f"Bearer {cust1_tok}"})
    record("API-PRIV-04", "DPDP Privacy", "GET /privacy/grievances", sc, [200], sc == 200, ms)

    # Dispute create & list (owner)
    sc, dd, ms = req("POST", f"{API}/api/v1/disputes", {"booking_id": b_id, "reason": "late_arrival", "description": "QA live dispute test"}, {"Authorization": f"Bearer {cust1_tok}"})
    d_id = (dd.get("data") or {}).get("id", "") if isinstance(dd, dict) else ""
    record("API-DISP-01", "Support", "POST /disputes", sc, [201], sc == 201 and bool(d_id), ms)
    sc, _, ms = req("GET", f"{API}/api/v1/disputes", headers={"Authorization": f"Bearer {cust1_tok}"})
    record("API-DISP-02", "Support", "GET /disputes", sc, [200], sc == 200, ms)
    sc, _, ms = req("GET", f"{API}/api/v1/disputes/{d_id}", headers={"Authorization": f"Bearer {cust2_tok}"})
    record("SEC-IDOR-03", "Security/IDOR", "GET /disputes/:id (cross-customer)", sc, [403], sc == 403, ms)
    sc, _, ms = req("POST", f"{API}/api/v1/disputes/{d_id}/resolve", {"resolution_outcome": "FULL_RELEASE", "notes": "hack"}, {"Authorization": f"Bearer {cust1_tok}"})
    record("SEC-RBAC-06", "Security/RBAC", "POST /disputes/:id/resolve (customer token)", sc, [403], sc == 403, ms)

    # Cancel booking
    sc, _, ms = req("POST", f"{API}/api/v1/bookings/{b_id}/cancel", {"reason": "QA cleanup"}, {"Authorization": f"Bearer {cust1_tok}"})
    record("API-BOOK-03", "Bookings", "POST /bookings/:id/cancel (owner)", sc, [200], sc == 200, ms)

    # Performance Benchmark: 60 concurrent GET /profs & POST /bookings/quote
    latencies = []
    errors = 0
    t_start = time.perf_counter()
    with concurrent.futures.ThreadPoolExecutor(max_workers=12) as pool:
        futs = [pool.submit(req, "GET", f"{API}/api/v1/profs") for _ in range(60)]
        for f in concurrent.futures.as_completed(futs):
            sc, _, ms = f.result()
            latencies.append(ms)
            if sc != 200:
                errors += 1
    total_s = time.perf_counter() - t_start
    lat_sorted = sorted(latencies)
    p50 = statistics.median(lat_sorted)
    p90 = lat_sorted[int(0.90 * len(lat_sorted)) - 1]
    p95 = lat_sorted[int(0.95 * len(lat_sorted)) - 1]
    p99 = lat_sorted[int(0.99 * len(lat_sorted)) - 1]
    rps = len(latencies) / total_s
    record("PERF-01", "Performance", "60 concurrent GET /profs", 200 if errors == 0 else 500, [200], errors == 0, p95,
           f"avg={statistics.mean(lat_sorted):.2f}ms p50={p50:.2f}ms p90={p90:.2f}ms p95={p95:.2f}ms p99={p99:.2f}ms rps={rps:.1f} errs={errors}")

    print(json.dumps({
        "summary": {
            "total": len(results),
            "passed": sum(1 for r in results if r["status"] == "PASS"),
            "failed": sum(1 for r in results if r["status"] == "FAIL"),
        },
        "perf": {
            "requests": len(latencies),
            "concurrency": 12,
            "avg_ms": round(statistics.mean(lat_sorted), 2),
            "p50_ms": round(p50, 2),
            "p90_ms": round(p90, 2),
            "p95_ms": round(p95, 2),
            "p99_ms": round(p99, 2),
            "rps": round(rps, 2),
            "errors": errors,
        },
        "results": results,
    }, indent=2))

if __name__ == "__main__":
    main()
