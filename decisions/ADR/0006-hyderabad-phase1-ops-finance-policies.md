# ADR-0006: Hyderabad Phase 1 Operations & Finance Policies

- **Status:** Accepted (Founder-approved 2026-12-01)
- **Scope:** Phase 1 (Hyderabad D2C Homeowner-to-Skilled-Worker MVP)

## Context
Following the Hyderabad unit economics analysis (`HYDERABAD_UNIT_ECONOMICS_AND_PRICING_MODEL.md`) and operational playbook drafting (`PHASE_1_SUPPORT_AND_DISPUTE_PLAYBOOK.md`), four Phase 1 policy defaults required founder sign-off prior to launch.

## Decisions

1. **Post-Dispatch Cancellation & Customer No-Show Fees**
   - **0–5 minutes post-booking (or pre-acceptance):** ₹0 (Free).
   - **En-route cancellation (>5 min post-booking, worker accepted & in transit, pre-arrival):** ₹149 flat (₹120.00 worker pass-through, ₹24.58 platform recovery, ₹4.42 GST).
   - **On-site customer no-show (worker GPS within 200m + 15-min wait + Ops call check):** ₹249 flat (₹200.00 worker pass-through, ₹41.53 platform recovery, ₹7.47 GST).
   - **COD & WorkPass:** COD cancellations add ₹149/₹249 as a pending customer UPI balance while crediting the worker from the dispute reserve; WorkPass waives the first late cancellation per month.

2. **Worker Base-Wage Payout Timing**
   - **Default:** **T+1 (10:00 AM IST daily UPI batch)** with instant escrow freeze if a booking enters `DISPUTED`.
   - **Risk-Gated 48-Hour Hold (Exceptions Only):** Applied to new PROFs on Jobs 1–3, manual `OTP_TECH_ISSUE` overrides, and Multi-Day bookings > ₹3,000.
   - **Tail Disputes (Hours 18–48):** Valid post-payout refunds draw from the 0.50% GMV Dispute Reserve and debit the worker's ledger against future payouts.

3. **COD Fee + ₹39 Safety Cover + 18% GST Recovery Mechanics**
   - **Real-Time Worker Ledger (`ledger_balance`):** Debit NENAV's owed share upon COD job completion and auto-net against future digital/UPI/WorkPass T+1 payouts.
   - **Hard `-₹500` COD Cap:** Automatically suspend COD eligibility when a worker's unpaid COD balance reaches `-₹500` until cleared via digital jobs or in-app UPI QR payment.
   - **No Day-1 Security Deposit:** Preserve *adda* onboarding conversion; require explicit worker `"Cash Collected"` confirmation paired with an SMS/WhatsApp server-total receipt to the customer.

4. **Dispute Arbitration Model (`/admin/disputes/{id}/resolve`)**
   - **Rework-First Ops Rule:** Offer a free rework visit before touching escrow for `QUALITY_DEFECT`.
   - **`PARTIAL_SPLIT` Support from Day 1:** Support integer split fields (`customer_refund_paise` + `worker_release_paise`, `sum <= escrow_amount`) alongside `FULL_REFUND` and `FULL_RELEASE` presets.

## Follow-Up
- Confirm exact GST treatment on forfeited cancellation fees and partial-split fee waivers with a Chartered Accountant prior to production invoicing.
- Implement `PARTIAL_SPLIT` fields on `/admin/disputes/{id}/resolve` and worker `ledger_balance` schema in Go Core.
