# NENAV — Phase 1.1: Founder & Business Strategy Audit

**Audit Date:** 2026-12-01  
**Auditor:** Business Strategist (on behalf of Founder / Chief of Staff)  
**Scope:** NENAV Phase 1 — Hyderabad D2C Homeowner-to-Skilled-Worker MVP  
**Classification:** Internal Audit Deliverable (Read-Only Assessment; No Source Code Modified)

---

## 1. Executive Summary & Launch Readiness Verdict

**Verdict: NO-GO for Commercial Launch until P0 Pricing, Ledger, and Policy-to-Code Gaps Are Closed.**

NENAV's Phase 1 strategic thesis—combining transparent server-authoritative pricing, 10-job 0% worker commission graduation, facilitation-only GST invoicing, bilateral 4-digit OTP check-in, and WorkPass recurring subscriptions—is commercially sound on paper. However, this audit of the actual repository artifacts reveals **critical disconnects between the approved business/pricing specifications and the implemented Go/Python backend**:

1. **Active Overcharging Bug (`BIZ-001`, P0):** `CalculateQuote()` ignores `BaseHalfDayRate` and `BaseFullDayRate` from the Hyderabad rate card (`000007_hyderabad_trade_rate_card.up.sql`), multiplying `BaseHourlyRate * hours` across all durations. This overcharges Half-Day customers by **+24.7%**, Full-Day by **+42.4%**, and 3-Day Multi-Day by **+48.5%**.
2. **Unwired Financial & COD Ledger (`BIZ-002`, P0):** While `000009_enterprise_ledger_and_audit.up.sql` defines `ledger_accounts`, `ledger_entries`, `payouts`, `cancellation_fees`, and `prof_profiles.ledger_balance_paise`, **zero Go services or repositories read or write these tables**. The ADR-0006 `-₹500` COD cap, T+1/48h payout holds, and COD cancellation fee recovery are not enforced in code.
3. **Unimplemented WorkPass Moat (`BIZ-003`, P0):** `workpasses` (`000002_marketplace.up.sql`) has no application logic, billing, or 1-waiver/month enforcement—removing the primary anti-disintermediation moat and Month-1 CAC payback lever assumed in `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md`.
4. **Liquidity & SLA Feasibility (`BIZ-006`, P1):** Launching across 10 Hyderabad clusters and 8 trades simultaneously with a **15.0 km** straight-line radius (`ST_DWithin`) and `<45 min` arrival SLA is operationally unviable in Hyderabad traffic and fragments Day-1 supply.

---

## 2. Summary Register of Findings (P0–P4)

| ID | Priority | Category | Finding Summary | Primary Evidence |
| :--- | :--- | :--- | :--- | :--- |
| **`BIZ-001`** | **P0** | Pricing / Code | `CalculateQuote()` ignores `BaseHalfDayRate` & `BaseFullDayRate`, overcharging 4h/8h/Multi-Day by 25%–49% | `backend/internal/domain/booking/booking.go`, `backend/internal/service/booking_service.go` |
| **`BIZ-002`** | **P0** | Ledger / COD | `000009` ledger, `payouts`, `cancellation_fees`, and `-₹500` COD cap are completely unwired in Go Core | `backend/migrations/000009_enterprise_ledger_and_audit.up.sql`, `backend/internal/service/` |
| **`BIZ-003`** | **P0** | Retention / LTV | WorkPass subscription engine (`workpasses`) has zero backend implementation; cancellation waiver is unbounded | `backend/migrations/000002_marketplace.up.sql`, `booking_service.go`, `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` |
| **`BIZ-004`** | **P1** | Monetization | `ApproveAdditionalWork()` adds labor+material to `TotalAmount` with 0% fee, 0% GST, and no escrow capture | `backend/internal/service/booking_service.go`, `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` |
| **`BIZ-005`** | **P1** | Unit Economics | CM1 omits Ops/Rework costs; B2C CAC (₹220–₹250) & 30-job PROF lifespan are aggressive; insurance uncontracted | `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md`, `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` |
| **`BIZ-006`** | **P1** | Liquidity / Geo | 15 km radius + 10 clusters + 8 trades conflicts with `<45 min` arrival SLA; Python `DISTANCE_FEE` unaligned with Go | `PRD.md`, `matching_service.go`, `services/algorithms/app/scoring.py` |
| **`BIZ-007`** | **P1** | Tax / Legal | Facilitation-only 18% GST (pure-agent) & cancellation/partial-split GST lack CA sign-off | `decisions/ADR/0006-hyderabad-phase1-ops-finance-policies.md`, `PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` |
| **`BIZ-008`** | **P2** | Disintermediation | Non-WorkPass repeat & Multi-Day bookings have high cash-bypass risk after Day-1 arrival | `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` |
| **`BIZ-009`** | **P2** | Supply Retention | Pricing model promises Same-Day EOD payout while ADR-0006 mandates T+1 and 48h hold on Jobs 1–3 | `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md`, `decisions/ADR/0006-hyderabad-phase1-ops-finance-policies.md` |
| **`BIZ-010`** | **P2** | Competition | ₹626.29 minimum (2h Electrician) is 2x–3x costlier than local/UC micro-repairs; needs sharper positioning | `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md`, `PRD.md` |
| **`BIZ-011`** | **P2** | Compliance | `legal/compliance/`, `customer-research/`, and `financial-models/` contain only `.gitkeep` | `repositories/NENAV-PRODUCT-MANAGEMENT/` |
| **`BIZ-012`** | **P3** | Cancellation | `CancelBooking()` computes 5-min free window from `b.UpdatedAt`, which GPS pings reset | `backend/internal/service/booking_service.go` |
| **`BIZ-013`** | **P3** | Fundraising | No 12-month P&L, fixed OpEx burn model, or breakeven order-volume target for seed readiness | `repositories/NENAV-PRODUCT-MANAGEMENT/finance/financial-models/` |
| **`BIZ-014`** | **P4** | Dispatch | `MatchWorker()` silently falls back to Hyderabad city center (`17.385, 78.486`) when coords are missing | `backend/internal/service/matching_service.go` |

---

## 3. Detailed Audit Findings

### P0 — Launch Blockers

#### `BIZ-001`: `CalculateQuote()` Ignores Half-Day & Full-Day Rate Card (25%–49% Overcharge)
- **Priority:** `P0`
- **Evidence:**
  - `backend/internal/domain/booking/booking.go` (`CalculateQuote`, L246–L286; specifically L262: `baseWage := baseHourlyRate * hours * workerCount`)
  - `backend/internal/service/booking_service.go` (`resolveBaseHourlyRate`, L70–L87; `CreateBooking`, L113–L126)
  - `backend/migrations/000007_hyderabad_trade_rate_card.up.sql` (L6–L21)
  - `repositories/NENAV-PRODUCT-MANAGEMENT/business/pricing/HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` (Section 2, L31–L40)
- **Observation:** Migration `000007` and `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` define discounted shift rates (`TRADE_ELEC`: ₹249/hr, Half-Day 4h = **₹799**, Full-Day 8h = **₹1,399**; `TRADE_MASON`: ₹269/hr, Full-Day = **₹1,449**). However, `BookingService` only reads `BaseHourlyRate` and `CalculateQuote()` multiplies `baseHourlyRate * hours`.
  - **Electrician Half-Day (4h):** Code quotes `₹996` base wage vs `₹799` published (**+24.7% overcharge**).
  - **Electrician Full-Day (8h):** Code quotes `₹1,992` base wage vs `₹1,399` published (**+42.4% overcharge**).
  - **Mason Multi-Day (3 Days / 24h):** Code quotes `₹6,456` base wage vs `₹4,347` published (**+48.5% overcharge**).
- **Business / User Impact:** Destroys conversion on Half-Day, Full-Day, and Multi-Day bookings by pricing NENAV 30%–65% above offline Hyderabad *addas* (₹900–₹1,250/day), directly contradicting the unit economics model.
- **Proposed Solution:** Update `CalculateQuote()` (or add a shift-aware overload) and `BookingService` to pass `BaseHalfDayRate` for `DurationHalfDay`, `BaseFullDayRate` for `DurationFullDay`, and `days * BaseFullDayRate` for `DurationMultiDay`, using `BaseHourlyRate * hours` strictly for `DurationHourly` (2–3h).

#### `BIZ-002`: Enterprise Ledger, T+1/48h Payouts, and `-₹500` COD Cap Are Unwired in Go Core
- **Priority:** `P0`
- **Evidence:**
  - `backend/migrations/000009_enterprise_ledger_and_audit.up.sql` (L3–L61)
  - `decisions/ADR/0006-hyderabad-phase1-ops-finance-policies.md` (Decisions 1–3, L11–L26)
  - `backend/internal/service/booking_service.go` (`CancelBooking`, L457–L513)
  - `backend/internal/service/payment_service.go` (`ConfirmCashPayment`, L95–L123)
- **Observation:** Migration `000009` creates `ledger_accounts`, `ledger_entries`, `payouts`, `cancellation_fees`, and `prof_profiles.ledger_balance_paise`, but a codebase search across `backend/internal/` shows **zero references** to any of these tables/columns. Specifically:
  - `CancelBooking` computes `feeINR` and publishes an event, but for COD bookings (`PaymentStatus == "pending"`), it neither records a pending customer UPI balance in `cancellation_fees` nor credits the worker from the Dispute Reserve.
  - `CompleteBooking` and `ConfirmCashPayment` do not create `payouts` rows (T+1 vs `held_48h` for Jobs 1–3 / `OTP_TECH_ISSUE` / Multi-Day >₹3,000) or debit `prof_profiles.ledger_balance_paise` for platform fee + ₹39 safety cover + 18% GST on COD jobs.
  - `SearchPROFs` does not filter out workers whose `ledger_balance_paise <= -50000` (`-₹500` COD cap).
- **Business / User Impact:** Direct cash leakage on COD jobs (workers collect full cash from customers with no automated recovery of NENAV's fee/safety/GST share), uncollected COD cancellation fees, and manual payout reconciliation risk.
- **Proposed Solution:** Implement `LedgerService` and `PayoutService` in Go Core wired to `CompleteBooking`, `ConfirmCashPayment`, and `CancelBooking`, plus a COD eligibility check in `SearchPROFs` / job acceptance.

#### `BIZ-003`: WorkPass Subscription Engine Has Zero Application Logic
- **Priority:** `P0`
- **Evidence:**
  - `backend/migrations/000002_marketplace.up.sql` (`workpasses` table, L228–L240)
  - `repositories/NENAV-PRODUCT-MANAGEMENT/business/pricing/HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` (Section 5, L125–L164)
  - `backend/internal/service/booking_service.go` (`CancelBooking`, L473)
- **Observation:** `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` relies on WorkPass (₹499/mo Residential, ₹1,999/mo SME, ₹4,999/mo Enterprise) for **88.9% CM1**, **₹6,340 annualized LTV**, and **Month-1 CAC payback**. However, `backend/internal/` has no `workpasses` repository, service, subscription checkout, or recurring schedule generator. Furthermore, `CancelBooking` (L473) passes `b.DurationType == booking.DurationRecurring` as `isWorkPass`, which waives **unlimited** cancellations instead of `ADR-0006`'s "1st late cancellation per month".
- **Business / User Impact:** Without WorkPass, NENAV has no recurring subscription cash flow to offset B2C CAC, and its primary anti-disintermediation moat (2h replacement + ₹25k damage cover + consolidated GST) is unavailable at launch.
- **Proposed Solution:** Either implement WorkPass subscription management (UPI AutoPay/mandate, monthly waiver counter, recurring booking creation) prior to launch, OR formally descope WorkPass to Phase 1.5 and revise Phase 1 CAC payback & LTV targets downward.

---

### P1 — High-Risk Commercial, Operational & Tax Gaps

#### `BIZ-004`: `ApproveAdditionalWork()` Leaks Platform Fee, GST, and Escrow Capture
- **Priority:** `P1`
- **Evidence:**
  - `backend/internal/service/booking_service.go` (`ApproveAdditionalWork`, L356–L391, specifically L373–L374)
  - `backend/internal/domain/booking/booking.go` (`AdditionalWorkQuote`, L61–L70)
  - `repositories/NENAV-PRODUCT-MANAGEMENT/operations/PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` (Article 11, L54)
- **Observation:** `ApproveAdditionalWork` executes `b.Quote.Subtotal += b.AdditionalWork.TotalAmount` and `b.Quote.TotalAmount += b.AdditionalWork.TotalAmount` without applying the duration-tiered platform fee (8%–14%), without computing 18% GST on the incremental facilitation fee, without updating `b.Quote.BaseWage`, and without capturing an incremental online payment if the booking is already `escrowed`. Meanwhile, Article 11 of the Support Playbook states Phase 1 is strictly **labor-only** (materials reimbursed via shop receipt).
- **Business / User Impact:** Creates an arbitrage loophole where users book the 2h minimum and add 4–6 hours via `AdditionalWork` at 0% platform fee and 0% GST, and leaves online escrow under-funded.
- **Proposed Solution:** Restrict `AdditionalWorkQuote` to labor extensions (or separate 0-fee receipt-backed materials), apply platform fee + 18% GST to `LaborCost`, update `BaseWage`, and trigger incremental payment capture/COD delta.

#### `BIZ-005`: Unit Economics Model Omits Ops/Rework Costs & Uses Optimistic CAC/Lifespan Assumptions
- **Priority:** `P1`
- **Evidence:**
  - `repositories/NENAV-PRODUCT-MANAGEMENT/business/pricing/HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` (Sections 4, 6, 7, L84–L115, L170–L211)
  - `repositories/NENAV-PRODUCT-MANAGEMENT/operations/PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` (Section 3.1–3.4, L63–L135)
- **Observation:**
  1. **Unmodeled Ops & Rework COGS:** The Support Playbook mandates `<15m` live SOS outreach, `<10m` triage on delayed/unassigned jobs, manual `OTP_TECH_ISSUE` calls, and a **Rework-First Ops Rule** (free rework visit for `QUALITY_DEFECT`). COGS only includes a `0.50% GMV` (₹3.13/order) dispute reserve. A single ₹498 free rework visit erases the CM1 of **~7 hourly orders** (`+₹70.92` each).
  2. **Aggressive B2C CAC (₹220–₹250):** Assumes ₹35–₹45 CPI and **18% install-to-first-completed-booking** conversion. In Hyderabad's competitive home-services market, a realistic 6%–10% conversion yields **₹350–₹750 CAC** (5–10 orders to payback, not 2.6).
  3. **Aggressive PROF Lifespan (30 Jobs):** Amortizes ₹154.50 KYC over 30 completed jobs (`₹5.15/order`). Early-stage *adda* supply churns heavily if daily utilization falls below 1.2 jobs/day.
  4. **Uncontracted Insurance (`₹18/shift`):** No signed Digit/ICICI Lombard group policy exists in `legal/compliance/`.
- **Business / User Impact:** Risk of negative CM1/CM2 during the first 90 days of pilot operations if rework or CAC exceeds base assumptions.
- **Proposed Solution:** Add a 3-scenario sensitivity matrix (Conservative / Base / Optimistic) to `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` including a ₹15–₹25/order Ops & Rework allocation, and execute the group micro-insurance binder before charging customers ₹39/shift.

#### `BIZ-006`: 15 km Radius, 10 Clusters & 8 Trades Threaten Liquidity and `<45 min` Arrival SLA
- **Priority:** `P1`
- **Evidence:**
  - `repositories/NENAV-PRODUCT-MANAGEMENT/product/PRD.md` (L7, L47, L161)
  - `backend/internal/service/matching_service.go` (L18, L61)
  - `services/algorithms/app/scoring.py` (L17: `DISTANCE_FEE_PAISE_PER_KM = 1500`, L68: `max_radius_km = 15.0`)
- **Observation:**
  1. **Traffic vs Radius:** A 15.0 km straight-line radius (`ST_DWithin`) across Hyderabad equals 18–24 km road travel (45–75+ minutes in peak traffic), making `<45 min` Instant arrival SLA unachievable for distant matches and causing worker rejections on low-ticket 2h jobs (₹498).
  2. **Supply Fragmentation:** Launching 8 trades across 10 Hyderabad clusters simultaneously requires 250–400+ active online PROFs daily just to avoid high `ErrNoWorkersAvailable` rates.
  3. **Hidden Distance Fee Mismatch:** `scoring.py` (L17) defines `DISTANCE_FEE_PAISE_PER_KM = 1500` (₹15/km beyond free radius), which is absent from `CalculateQuote()` and `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md`.
- **Business / User Impact:** High unfulfilled Instant Dispatch requests, SLA breaches, and high customer bounce on first session.
- **Proposed Solution:** Gate Weeks 1–4 of the Hyderabad pilot to **2–3 contiguous West Hyderabad micro-clusters** (Kondapur–Madhapur–Gachibowli), tighten Instant Dispatch radius to **5–7 km** (keeping 15 km for Scheduled ≥2h), and prioritize **3–4 high-frequency trades** (Electrician, Plumber, Carpenter, Cleaner) before scaling to all 8. Remove or align `DISTANCE_FEE_PAISE_PER_KM` in `scoring.py`.

#### `BIZ-007`: Facilitation-Only GST & Cancellation/Partial-Split Tax Treatment Lack CA Sign-Off
- **Priority:** `P1`
- **Evidence:**
  - `decisions/ADR/0006-hyderabad-phase1-ops-finance-policies.md` (Follow-Up, L32)
  - `repositories/NENAV-PRODUCT-MANAGEMENT/business/pricing/HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` (L20, L101)
  - `repositories/NENAV-PRODUCT-MANAGEMENT/operations/PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md` (L145)
- **Observation:** NENAV invoices 18% GST solely on its facilitation & safety fee (`₹19.57` on a `₹626.29` order), treating `BaseWage` (`₹498`) as pure pass-through. Under Indian GST law, if NENAV's Terms of Service, invoice format, and escrow flow do not strictly satisfy pure-agent / intermediary criteria (versus principal supplier under Section 9(5)), tax authorities can assess **18% GST on full GMV** (`₹112.73` vs `₹19.57`). Cancellation fee GST (`₹4.42` / `₹7.47`) and partial-split fee waivers are also explicitly pending CA confirmation.
- **Business / User Impact:** Severe retroactive GST liability and penalty exposure.
- **Proposed Solution:** Obtain written CA / GST counsel sign-off on pure-agent invoicing, cancellation fee GST, and partial-split credit notes prior to processing live commercial transactions.

---

### P2 — Medium-Risk Strategy, Retention & Compliance Gaps

#### `BIZ-008`: Off-Platform Disintermediation Risk on Non-WorkPass & Multi-Day Jobs
- **Priority:** `P2`
- **Evidence:** `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` (Section 3 L74, Section 5 L129–L137)
- **Observation:** On Multi-Day (2–7 days) and repeat on-demand bookings outside WorkPass, once the worker and homeowner meet on Day 1, both can transact Days 2–7 in cash off-platform (saving customer 8%–14% + ₹39 + GST, and saving Job 11+ worker 4%–5%).
- **Business / User Impact:** Erodes Multi-Day and Job 11+ commission realization.
- **Proposed Solution:** Restrict rework warranty and ₹25,000 property damage protection strictly to active on-platform booked days, and prompt homeowners in `NENAV-USER` after Day-1 OTP check-in to extend/convert to WorkPass with a fee discount.

#### `BIZ-009`: Payout Timing Contradiction ("Same-Day EOD" vs "T+1 + 48h Hold on Jobs 1–3")
- **Priority:** `P2`
- **Evidence:** `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` (L103, L211) vs `decisions/ADR/0006-hyderabad-phase1-ops-finance-policies.md` (L18–L19)
- **Observation:** The pricing model markets **Same-Day EOD UPI payout** as NENAV's decisive retention anchor over offline contractors, whereas `ADR-0006` sets **T+1 (10:00 AM IST)** as default and imposes a **48-hour hold on Jobs 1–3**. Holding a new *adda* worker's wages for 48 hours on their first 3 jobs risks immediate distrust and churn.
- **Business / User Impact:** Higher early-stage PROF attrition during pilot onboarding.
- **Proposed Solution:** Update `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` to reflect `ADR-0006` (T+1), and consider releasing **50% EOD / 50% at 48h** on Jobs 1–3 for OTP-verified digital jobs to balance fraud control with worker trust.

#### `BIZ-010`: Competitive Positioning & 2-Hour Minimum Price Barrier (₹626.29 Floor)
- **Priority:** `P2`
- **Evidence:** `HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md` (L29, L95–L102), `PRD.md` (L15–L19)
- **Observation:** Enforcing a strict 2-hour minimum means the cheapest Electrician/Plumber booking is **₹626.29** (₹498 wage + ₹69.72 fee + ₹39 safety + ₹19.57 GST). In Hyderabad, Urban Company's micro-task inspection/repair starts at ₹199–₹299, and local society electricians charge ₹300–₹400 for a quick 30-minute fix.
- **Business / User Impact:** High sticker-shock bounce rate for single-task micro-repairs; NENAV wins primarily on **multi-task 2h+ bundles, Half-Day, and Full-Day** jobs.
- **Proposed Solution:** Explicitly market Phase 1 around "Multi-Task / Half-Day / Full-Day Skilled Work" (and RWA/villa maintenance) rather than competing head-on with 15-minute micro-repairs, or test a 1-hour diagnostic SKU later once density is proven.

#### `BIZ-011`: Empty Legal, Compliance, Customer Research & Financial Model Folders
- **Priority:** `P2`
- **Evidence:** `repositories/NENAV-PRODUCT-MANAGEMENT/legal/compliance/.gitkeep`, `research/customer-research/.gitkeep`, `finance/financial-models/.gitkeep`
- **Observation:** No DPDP Act 2023 Privacy Policy, Marketplace Terms of Service, Independent Worker Agreement, or primary Hyderabad customer/worker interview logs are committed.
- **Business / User Impact:** Regulatory exposure under DPDP Act 2023 when collecting Aadhaar/PAN/selfies, and unvalidated willingness-to-pay assumptions.
- **Proposed Solution:** Commit DPDP-compliant legal templates and structured pilot discovery notes before onboarding external pilot users.

---

### P3–P4 — Medium/Low Priority Fixes & Readiness

#### `BIZ-012`: `CancelBooking()` Uses `b.UpdatedAt` Instead of `AcceptedAt`, Enabling Free Late Cancellations
- **Priority:** `P3`
- **Evidence:** `backend/internal/service/booking_service.go` (`CancelBooking`, L472: `elapsed := now.Sub(b.UpdatedAt)`; `UpdateLocation`, L438: `b.UpdatedAt = now`)
- **Observation:** `UpdateLocation` updates `b.UpdatedAt` on every worker GPS ping while en route. Because `CancelBooking` computes the 5-minute free cancellation window using `now.Sub(b.UpdatedAt)`, any GPS ping resets `elapsed` to ~0 seconds, waiving the ₹149 en-route cancellation fee.
- **Business / User Impact:** Workers traveling en route receive ₹0 compensation on late cancellations.
- **Proposed Solution:** Add `AcceptedAt *time.Time` to `Booking` and compute `elapsed := now.Sub(*b.AcceptedAt)` in `CancelBooking`.

#### `BIZ-013`: Missing 12-Month P&L, Burn Rate & Seed Fundraising Model
- **Priority:** `P3`
- **Evidence:** `repositories/NENAV-PRODUCT-MANAGEMENT/finance/financial-models/.gitkeep`
- **Observation:** Unit economics are modeled per order, but there is no monthly fixed-cost budget (ops team, engineering, cloud, field scouts), cash runway model, or breakeven monthly order target for investor diligence.
- **Business / User Impact:** Delays seed fundraising readiness.
- **Proposed Solution:** Author a 12-month Hyderabad Pilot P&L & Cashflow model in `finance/financial-models/`.

#### `BIZ-014`: Silent City-Center Coordinate Fallback in `MatchWorker()`
- **Priority:** `P4`
- **Evidence:** `backend/internal/service/matching_service.go` (L53–L59)
- **Observation:** Missing booking coordinates silently default to `17.385044, 78.486671` (central Hyderabad), ~15–20 km from the West Hyderabad launch corridor.
- **Business / User Impact:** False `ErrNoWorkersAvailable` errors or misrouted dispatches.
- **Proposed Solution:** Validate non-zero geocoded coordinates on `CreateBooking` before transitioning to `StatusSearching`.

---

## 4. Recommended Pre-Launch Action Sequence

1. **Immediate (P0 Engineering):** Fix `CalculateQuote()` to honor `BaseHalfDayRate` / `BaseFullDayRate` (`BIZ-001`), wire `000009` ledger/payouts/COD `-₹500` cap (`BIZ-002`), and either ship WorkPass MVP or descope it from Phase 1 financial targets (`BIZ-003`).
2. **Pre-Pilot Commercial & Legal (P1):** Secure CA sign-off on facilitation-only GST (`BIZ-007`), execute group micro-insurance (`BIZ-005`), fix `ApproveAdditionalWork()` fee/GST/escrow logic (`BIZ-004`), and narrow Week 1–4 launch to **2–3 West Hyderabad clusters** with a **5–7 km Instant radius** (`BIZ-006`).
3. **Pilot Hardening (P2–P4):** Fix `CancelBooking()` `AcceptedAt` timestamp (`BIZ-012`), align payout messaging (`BIZ-009`), publish DPDP legal docs (`BIZ-011`), and build the 12-month seed P&L (`BIZ-013`).
