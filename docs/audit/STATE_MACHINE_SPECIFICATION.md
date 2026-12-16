# NENAV — State Machine Specification (`STATE_MACHINE_SPECIFICATION.md`)

**Date:** 2026-12-01  
**Author:** Product Manager (synthesized from Phase 1.1–1.11 Audits, `booking.go`, `000002`–`000009` migrations, and `ADR-0006`)  
**Scope:** Authoritative state machines, valid transitions, guards, side effects, and schema/code alignment fixes for **Bookings**, **Payments & Payouts**, **Disputes**, **Worker KYC & Availability**, and **WorkPass**.

---

## 1. Booking State Machine (`bookings.status`)

**Current Audit Gaps:**
- `000002_marketplace.up.sql:92-104` CHECK constraint omits `'additional_work_pending'` (`DATABASE_AUDIT` #1).
- `nenav-api.v1.yaml:283` enum omits `ACCEPTED`/`assigned`, `ARRIVED`/`arrived`, `DISPUTED`/`disputed` (`PROD-001`).
- `accepted_at` is missing, causing `CancelBooking` to use `updated_at` (`BIZ-012`).

```
[draft] ──(submit: online)──▶ [pending_payment] ──(webhook/confirm)──▶ [searching]
   │                                                                        │
   └────────────────────────(submit: COD)───────────────────────────────────┘
                                                                            ▼
[completed] ◀──(complete/cash-confirm)── [in_progress] ◀──(4-digit OTP)── [arrived] ◀──(arrived)── [en_route] ◀──(start_travel)── [assigned]
   │                                          │  ▲                                                      │                             │
   │                                  (propose│  │approve +                                             │                             │
   │                                  add_work)  │capture                                               ▼                             ▼
   │                                          ▼  │                                                [cancelled] ◀───────────────────────┘
   │                              [additional_work_pending]
   │
   └──(dispute opened within SLA)──▶ [disputed] ──(resolved)──▶ [completed | cancelled]
```

| From State | Event / Trigger | To State | Guards & Validation | Required Atomic Side Effects |
| :--- | :--- | :--- | :--- | :--- |
| `draft` | `SubmitBooking` | `pending_payment` / `searching` | Valid geocoded lat/lng (`!= 0`), valid `DurationType` rate card (`BIZ-001`). | If `online`: call `gateway.CreateOrder`, go `pending_payment`. If `cod`: go `searching` + `XADD` to dispatch stream. |
| `pending_payment` | `PaymentCaptured` | `searching` | HMAC-SHA256 verified (`gateway.VerifySignature`); `FOR UPDATE`. | Mark `payments.status = 'captured'`; enqueue dispatch stream (`XADD`). |
| `searching` | `ClaimBooking` | `assigned` | `FOR UPDATE` + `assigned_prof_id IS NULL`; PROF `kyc_status='verified'`, `is_available=true`, `ledger_balance_paise > -50000`. | Set `assigned_prof_id`, `accepted_at = NOW()`, `prof.is_available = false`. |
| `assigned` | `StartTravel` | `en_route` | Caller == `assigned_prof_id`. | Emit SSE to `booking:*`, `customer:*`, `prof:*`. |
| `en_route` | `MarkArrived` | `arrived` | Caller == `assigned_prof_id`; GPS within 200m (or logged override). | Record `arrived_at = NOW()`. |
| `arrived` | `VerifyCheckinOTP` | `in_progress` | `checkin_attempts < 5` (persisted in Postgres); 4-digit OTP matches (or Ops `OTP_TECH_ISSUE`). | Increment `checkin_attempts` on fail (lock at 5 -> `429`). On success: set `started_at = NOW()`. |
| `in_progress` | `ProposeAdditionalWork` | `additional_work_pending` | Caller == `assigned_prof_id`; labor-only + receipt materials. | Persist `additional_work_json` in Postgres; notify customer via SSE/push. |
| `additional_work_pending` | `ApproveAdditionalWork` | `in_progress` | Caller == `customer_id`; incremental online capture if `escrowed`. | Apply duration-tier fee (8%–14%) + 18% GST on `LaborCost`; update `Quote`. |
| `in_progress` | `CompleteBooking` | `completed` | Online: `payments.status='captured'`; COD: bilateral `ConfirmCashPayment`. | Set `prof.is_available = true`; write `000009` ledger entries + `payouts` row (`scheduled_t1` or `held_48h`); increment `total_jobs`. |
| `pending_payment`..`arrived` | `CancelBooking` | `cancelled` | `now.Sub(accepted_at) > 5m` -> ₹149 fee (`ADR-0006`); on-site no-show -> ₹249. | Set `prof.is_available = true`; record `cancellation_fees` if COD; credit worker on late cancel. |
| `in_progress` / `completed` | `OpenDispute` | `disputed` | Caller is `customer_id` or `assigned_prof_id`. | Freeze active `payouts` row (`frozen_dispute`). |

---

## 2. Payments & Payouts State Machines

### 2A. Customer Payment (`payments.status`)
- **States:** `pending` → `authorized` → `captured` → (`refund_pending` → `partially_refunded` | `refunded`), or `pending` → `failed`.
- **Invariants:**
  - `GatewayOrderID` must be populated at `CreateBooking` for `online` payments (`BACKEND_AUDIT` #1).
  - Transitions from `pending` → `captured` must be guarded by `FOR UPDATE` + idempotency check (`DATABASE_AUDIT` #2).
  - `ON DELETE CASCADE` on `payments` and `refunds` (`000002:160-182`) must be changed to `RESTRICT` (`DATABASE_AUDIT` #7).

### 2B. Worker Payout (`payouts.status` — Migration `000009`)
- **States:** `scheduled_t1` | `held_48h` → `processing` → `paid` | `failed`; any un-disbursed payout → `frozen_dispute` on `OpenDispute`.
- **Guards (`ADR-0006`):**
  - `held_48h` applies automatically when: `prof.total_jobs <= 3`, OR check-in used `OTP_TECH_ISSUE`, OR Multi-Day `total_amount > ₹3,000`.
  - All other online completed jobs enter `scheduled_t1` (10:00 AM IST batch).
  - COD jobs do **not** create a payout; instead, `CompleteBooking` debits `prof_profiles.ledger_balance_paise` by `(platform_fee + ₹39 safety + 18% GST)`.

---

## 3. Dispute State Machine (`disputes.status`)

**Current Audit Gap:** `SEC-003` allows single-admin resolution for refunds > ₹5,000; `PROD-007` has fragmented categories across 4 surfaces.

```
[open] ──(ops claims)──▶ [investigating]
                              │
              ┌───────────────┴───────────────┐
       (refund <= ₹5,000)              (refund > ₹5,000)
              ▼                               ▼
   [resolved_* / closed]         [pending_second_approval]
                                              │
                                 (2nd admin != resolver)
                                              ▼
                                 [resolved_* / closed]
```

- **Canonical Categories (Unified across all 4 surfaces, `PROD-007`):** `LATE_ARRIVAL`, `NO_SHOW`, `INCOMPLETE_WORK`, `QUALITY_DEFECT`, `BILLING_DISCREPANCY`, `PROPERTY_DAMAGE`, `SAFETY_CONDUCT`.
- **Dual-Approval Guard (`SEC-003`):** If `outcome IN ('FULL_REFUND', 'PARTIAL_SPLIT')` and `customer_refund_paise > 500000`, transition to `pending_second_approval` instead of calling `ProcessRefund`. Only a distinct `admin` (`approver_id != resolver_id`) can finalize to `resolved_refund` / `resolved_partial_split` and release funds.

---

## 4. Worker KYC & Availability State Machines (`prof_profiles`)

### 4A. KYC State (`kyc_status`)
- **States:** `pending` → `submitted` → `under_review` → `verified` | `rejected` (resubmittable → `submitted`); `verified` → `suspended` (fraud/safety/SLA breach).
- **Guard:** Only `admin` role via `POST /api/v1/admin/profs/{id}/kyc` (with `privacy_access_logs` audit entry, `DPDP-005`) can transition `under_review` → `verified` / `rejected`.

### 4B. Operational Availability (`is_available` + COD Eligibility)
- **States:** `offline` ↔ `available` → `busy_on_job` (on `ClaimBooking`) → `available` (on `CompleteBooking` / `CancelBooking`) | `cod_capped_suspended` (when `ledger_balance_paise <= -50000`).
- **Guard:** `cod_capped_suspended` workers are excluded from COD dispatch in `SearchPROFs` and blocked from `ClaimBooking` on COD jobs until UPI ledger settlement brings balance > `-50000` paise.

---

## 5. WorkPass State Machine (`workpasses` — Migration `000002`)

**Decision Gate (`BIZ-003`, `PROD-011`):**
- **Option A (Phase 1.5 Descope — Recommended for Week 1 Hyderabad Pilot):** Mark `workpass_screen.dart` / `WorkPassView.jsx` as *"Coming Soon / Waitlist"* and remove `DurationRecurring` from `CancelBooking` unbounded waiver (`booking_service.go:473`).
- **Option B (If Shipped in Phase 1):**
  - **States:** `pending_mandate` → `active` ↔ `past_due` → `paused` | `cancelled` | `expired`.
  - **Invariants:** Track `late_cancel_waivers_used_this_month` (reset monthly; max `1` per `ADR-0006` instead of unlimited).
