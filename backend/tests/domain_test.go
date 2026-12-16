package tests

import (
	"context"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/booking"
	"github.com/nenav/nenav/backend/internal/domain/payment"
	"github.com/nenav/nenav/backend/internal/domain/prof"
	"github.com/nenav/nenav/backend/internal/events"
	"github.com/nenav/nenav/backend/internal/repository"
	"github.com/nenav/nenav/backend/internal/service"
)

func TestPricingEngine(t *testing.T) {
	// Base wage for 2 hours @ 249/hr with 1 worker (default/hourly tier):
	// Base wage = 249 * 2 * 1 = 498
	// Platform fee (14% hourly) = int(498 * 0.14) = 69
	// Safety cover = 39
	// Facilitation subtotal = 69 + 39 = 108
	// GST (18% on facilitation only) = int(108 * 0.18) = 19
	// Subtotal = 498 + 69 + 39 = 606
	// Total = 606 + 19 = 625
	quote := booking.CalculateQuote(249, 2, 1)

	if quote.BaseWage != 498 {
		t.Errorf("expected BaseWage 498, got %d", quote.BaseWage)
	}
	if quote.PlatformFee != 69 {
		t.Errorf("expected PlatformFee 69, got %d", quote.PlatformFee)
	}
	if quote.SafetyCover != 39 {
		t.Errorf("expected SafetyCover 39, got %d", quote.SafetyCover)
	}
	if quote.Subtotal != 606 {
		t.Errorf("expected Subtotal 606, got %d", quote.Subtotal)
	}
	if quote.GST != 19 {
		t.Errorf("expected GST 19, got %d", quote.GST)
	}
	if quote.TotalAmount != 625 {
		t.Errorf("expected TotalAmount 625, got %d", quote.TotalAmount)
	}
}

func TestPricingEngineDurationTiersAndFacilitationGST(t *testing.T) {
	cases := []struct {
		name         string
		rate         int
		hours        int
		workers      int
		durationType booking.DurationType
		wantBase     int
		wantPlatFee  int
		wantSafety   int
		wantGST      int
		wantTotal    int
	}{
		{
			name:         "hourly 2h lowercase",
			rate:         249,
			hours:        2,
			workers:      1,
			durationType: booking.DurationHourly,
			wantBase:     498,
			wantPlatFee:  69,
			wantSafety:   39,
			wantGST:      19,
			wantTotal:    625,
		},
		{
			name:         "half_day 4h",
			rate:         249,
			hours:        4,
			workers:      1,
			durationType: booking.DurationHalfDay,
			wantBase:     996,
			wantPlatFee:  119,
			wantSafety:   39,
			wantGST:      28,
			wantTotal:    1182,
		},
		{
			name:         "full_day 8h",
			rate:         249,
			hours:        8,
			workers:      1,
			durationType: booking.DurationFullDay,
			wantBase:     1992,
			wantPlatFee:  199,
			wantSafety:   39,
			wantGST:      42,
			wantTotal:    2272,
		},
		{
			name:         "multi_day 24h",
			rate:         249,
			hours:        24,
			workers:      1,
			durationType: booking.DurationMultiDay,
			wantBase:     5976,
			wantPlatFee:  478,
			wantSafety:   39,
			wantGST:      93,
			wantTotal:    6586,
		},
		{
			name:         "uppercase HALF_DAY",
			rate:         200,
			hours:        4,
			workers:      2,
			durationType: booking.DurationType("HALF_DAY"),
			wantBase:     1600,
			wantPlatFee:  192, // 12% of 1600
			wantSafety:   78,  // 39 * 2
			wantGST:      48,  // int((192 + 78) * 0.18) = int(48.6) = 48
			wantTotal:    1918,
		},
		{
			name:         "omitted duration_type infers full_day for 8h",
			rate:         200,
			hours:        8,
			workers:      1,
			durationType: "",
			wantBase:     1600,
			wantPlatFee:  160, // 10% of 1600
			wantSafety:   39,
			wantGST:      35, // int((160 + 39) * 0.18) = int(35.82) = 35
			wantTotal:    1834,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			q := booking.CalculateQuote(tc.rate, tc.hours, tc.workers, tc.durationType)
			if q.BaseWage != tc.wantBase {
				t.Errorf("BaseWage = %d, want %d", q.BaseWage, tc.wantBase)
			}
			if q.PlatformFee != tc.wantPlatFee {
				t.Errorf("PlatformFee = %d, want %d", q.PlatformFee, tc.wantPlatFee)
			}
			if q.SafetyCover != tc.wantSafety {
				t.Errorf("SafetyCover = %d, want %d", q.SafetyCover, tc.wantSafety)
			}
			if q.GST != tc.wantGST {
				t.Errorf("GST = %d, want %d", q.GST, tc.wantGST)
			}
			if q.TotalAmount != tc.wantTotal {
				t.Errorf("TotalAmount = %d, want %d", q.TotalAmount, tc.wantTotal)
			}
			if q.TotalAmount != q.BaseWage+q.PlatformFee+q.SafetyCover+q.GST {
				t.Errorf("TotalAmount %d != BaseWage(%d)+PlatformFee(%d)+SafetyCover(%d)+GST(%d)",
					q.TotalAmount, q.BaseWage, q.PlatformFee, q.SafetyCover, q.GST)
			}
		})
	}
}

func TestBookingStateMachine(t *testing.T) {
	// Valid transitions
	if !booking.CanTransition(booking.StatusDraft, booking.StatusPendingPayment) {
		t.Errorf("draft -> pending_payment should be valid")
	}
	if !booking.CanTransition(booking.StatusPendingPayment, booking.StatusSearching) {
		t.Errorf("pending_payment -> searching should be valid")
	}
	if !booking.CanTransition(booking.StatusSearching, booking.StatusAssigned) {
		t.Errorf("searching -> assigned should be valid")
	}
	if !booking.CanTransition(booking.StatusAssigned, booking.StatusEnRoute) {
		t.Errorf("assigned -> en_route should be valid")
	}
	if !booking.CanTransition(booking.StatusEnRoute, booking.StatusArrived) {
		t.Errorf("en_route -> arrived should be valid")
	}
	if !booking.CanTransition(booking.StatusArrived, booking.StatusInProgress) {
		t.Errorf("arrived -> in_progress should be valid")
	}
	if !booking.CanTransition(booking.StatusInProgress, booking.StatusCompleted) {
		t.Errorf("in_progress -> completed should be valid")
	}

	// Invalid transitions
	if booking.CanTransition(booking.StatusDraft, booking.StatusCompleted) {
		t.Errorf("draft -> completed should be invalid")
	}
	if booking.CanTransition(booking.StatusCancelled, booking.StatusInProgress) {
		t.Errorf("cancelled -> in_progress should be invalid")
	}
}

func TestMatchingAlgorithm15kmRadius(t *testing.T) {
	tradeElectrician := uuid.MustParse("10000000-0000-0000-0000-000000000001")
	custLat := 17.385044 // Charminar
	custLon := 78.486671

	profs := []prof.ProfProfile{
		{
			ID:              uuid.New(),
			TradeID:         tradeElectrician,
			Name:            "Nearby Worker",
			KYCStatus:       prof.KYCVerified,
			IsAvailable:     true,
			Rating:          4.8,
			ExperienceYears: 5,
			Latitude:        17.390000, // ~1 km away
			Longitude:       78.490000,
		},
		{
			ID:              uuid.New(),
			TradeID:         tradeElectrician,
			Name:            "Far Worker",
			KYCStatus:       prof.KYCVerified,
			IsAvailable:     true,
			Rating:          5.0,
			ExperienceYears: 10,
			Latitude:        17.700000, // ~35 km away (outside 15 km Hyderabad cutoff)
			Longitude:       78.700000,
		},
	}

	ranked := prof.RankPROFs(profs, tradeElectrician, custLat, custLon, 15.0)
	if len(ranked) != 1 {
		t.Fatalf("expected exactly 1 candidate within 15km radius, got %d", len(ranked))
	}
	if ranked[0].Name != "Nearby Worker" {
		t.Errorf("expected Nearby Worker, got %s", ranked[0].Name)
	}
}

func TestAuthServiceOTPAndSession(t *testing.T) {
	ctx := context.Background()
	store := repository.NewMemoryStore()
	bus := events.NewBus(nil)
	auth := service.NewAuthService(store, bus, "test-salt")

	phone := "9876543210"
	code, err := auth.SendOTP(ctx, "+91", phone, "login")
	if err != nil {
		t.Fatalf("send otp failed: %v", err)
	}

	if len(code) != 6 {
		t.Errorf("expected 6-digit otp, got %s", code)
	}

	// Verify with wrong code should fail
	_, _, err = auth.VerifyOTP(ctx, "+91", phone, "000000")
	if err == nil {
		t.Fatalf("expected error on wrong OTP, got nil")
	}

	// Verify with correct code
	user, session, err := auth.VerifyOTP(ctx, "+91", phone, code)
	if err != nil {
		t.Fatalf("verify otp failed: %v", err)
	}
	if user.Phone != phone {
		t.Errorf("expected user phone %s, got %s", phone, user.Phone)
	}
	if session.Token == "" {
		t.Errorf("expected session token, got empty string")
	}
}

func TestBilateralCashConfirmation(t *testing.T) {
	p := &payment.Payment{
		ID:        uuid.New(),
		BookingID: uuid.New(),
		UserID:    uuid.New(),
		Amount:    691,
		Currency:  "INR",
		Method:    payment.MethodCash,
		Status:    payment.StatusPending,
	}

	// Customer confirms
	both := p.ConfirmCash(true)
	if both {
		t.Errorf("should not be complete after only customer confirms")
	}
	if !p.CashCustomerConfirmed || p.CashProfConfirmed {
		t.Errorf("expected only customer confirmed")
	}

	// Worker confirms
	both = p.ConfirmCash(false)
	if !both {
		t.Errorf("should be complete after both parties confirm")
	}
	if p.Status != payment.StatusCaptured {
		t.Errorf("expected StatusCaptured, got %s", p.Status)
	}
}

func TestWorkerCommissionGraduationRates(t *testing.T) {
	cases := []struct {
		name               string
		baseWage           int
		durationType       booking.DurationType
		hours              int
		completedJobsCount int
		wantRate           float64
		wantCommission     int
		wantNetPayout      int
	}{
		// Jobs 1-10 (completed_jobs_count < 10): 0.0% across all duration types
		{
			name:               "job 1 hourly 0%",
			baseWage:           498,
			durationType:       booking.DurationHourly,
			hours:              2,
			completedJobsCount: 0,
			wantRate:           0.0,
			wantCommission:     0,
			wantNetPayout:      498,
		},
		{
			name:               "job 10 full_day 0%",
			baseWage:           1399,
			durationType:       booking.DurationFullDay,
			hours:              8,
			completedJobsCount: 9,
			wantRate:           0.0,
			wantCommission:     0,
			wantNetPayout:      1399,
		},
		{
			name:               "job 10 multi_day 0%",
			baseWage:           4347,
			durationType:       booking.DurationMultiDay,
			hours:              24,
			completedJobsCount: 9,
			wantRate:           0.0,
			wantCommission:     0,
			wantNetPayout:      4347,
		},
		// Job #11+ (completed_jobs_count >= 10): 5% standard, 4% multi_day, 0% workpass (recurring)
		{
			name:               "job 11 hourly 5%",
			baseWage:           498,
			durationType:       booking.DurationHourly,
			hours:              2,
			completedJobsCount: 10,
			wantRate:           0.05,
			wantCommission:     24, // int(498 * 0.05) = int(24.9) = 24
			wantNetPayout:      474,
		},
		{
			name:               "job 11 half_day 5%",
			baseWage:           800,
			durationType:       booking.DurationHalfDay,
			hours:              4,
			completedJobsCount: 10,
			wantRate:           0.05,
			wantCommission:     40,
			wantNetPayout:      760,
		},
		{
			name:               "job 12 full_day 5%",
			baseWage:           1400,
			durationType:       booking.DurationFullDay,
			hours:              8,
			completedJobsCount: 11,
			wantRate:           0.05,
			wantCommission:     70,
			wantNetPayout:      1330,
		},
		{
			name:               "job 11 multi_day 4%",
			baseWage:           4350,
			durationType:       booking.DurationMultiDay,
			hours:              24,
			completedJobsCount: 10,
			wantRate:           0.04,
			wantCommission:     174,
			wantNetPayout:      4176,
		},
		{
			name:               "job 11 workpass recurring 0%",
			baseWage:           649,
			durationType:       booking.DurationRecurring,
			hours:              4,
			completedJobsCount: 25,
			wantRate:           0.0,
			wantCommission:     0,
			wantNetPayout:      649,
		},
		{
			name:               "job 11 uppercase MULTI_DAY 4%",
			baseWage:           2000,
			durationType:       booking.DurationType("MULTI_DAY"),
			hours:              16,
			completedJobsCount: 10,
			wantRate:           0.04,
			wantCommission:     80,
			wantNetPayout:      1920,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := booking.CalculateWorkerPayout(tc.baseWage, tc.durationType, tc.hours, tc.completedJobsCount)
			if got.WorkerCommissionRate != tc.wantRate {
				t.Errorf("WorkerCommissionRate = %v, want %v", got.WorkerCommissionRate, tc.wantRate)
			}
			if got.WorkerCommission != tc.wantCommission {
				t.Errorf("WorkerCommission = %d, want %d", got.WorkerCommission, tc.wantCommission)
			}
			if got.WorkerNetPayout != tc.wantNetPayout {
				t.Errorf("WorkerNetPayout = %d, want %d", got.WorkerNetPayout, tc.wantNetPayout)
			}
		})
	}
}

func TestCompletedJobsCountIncrementAndGraduationLifecycle(t *testing.T) {
	ctx := context.Background()
	store := repository.NewMemoryStore()
	bus := events.NewBus(nil)
	paymentSvc := service.NewPaymentService(store, nil, nil, bus)
	bookingSvc := service.NewBookingService(store, nil, paymentSvc, bus)

	profID := uuid.New()
	tradeID := uuid.MustParse("10000000-0000-0000-0000-000000000001")
	customerID := uuid.New()

	err := store.CreatePROF(ctx, &prof.ProfProfile{
		ID:          profID,
		UserID:      uuid.New(),
		Name:        "Graduating Prof",
		TradeID:     tradeID,
		KYCStatus:   prof.KYCVerified,
		IsAvailable: true,
	})
	if err != nil {
		t.Fatalf("CreatePROF failed: %v", err)
	}

	completeOneJob := func(durationType booking.DurationType, hours int, method string) *booking.Booking {
		b, err := bookingSvc.CreateBooking(ctx, service.CreateBookingInput{
			CustomerID:    customerID,
			TradeID:       tradeID,
			ScheduledDate: "2026-12-01",
			TimeSlot:      "10:00-12:00",
			DurationType:  durationType,
			Hours:         hours,
			WorkerCount:   1,
			PaymentMethod: method,
		})
		if err != nil {
			t.Fatalf("CreateBooking failed: %v", err)
		}
		if method != "cash" {
			b.Status = booking.StatusSearching
			if err := store.UpdateBooking(ctx, b); err != nil {
				t.Fatalf("UpdateBooking failed: %v", err)
			}
		}
		if _, err := bookingSvc.ClaimBooking(ctx, b.ID, profID); err != nil {
			t.Fatalf("ClaimBooking failed: %v", err)
		}
		if _, err := bookingSvc.AdvanceLifecycle(ctx, b.ID, booking.StatusEnRoute, ""); err != nil {
			t.Fatalf("EnRoute failed: %v", err)
		}
		if _, err := bookingSvc.AdvanceLifecycle(ctx, b.ID, booking.StatusArrived, ""); err != nil {
			t.Fatalf("Arrived failed: %v", err)
		}
		if _, err := bookingSvc.AdvanceLifecycle(ctx, b.ID, booking.StatusInProgress, b.CheckinOTP); err != nil {
			t.Fatalf("Checkin failed: %v", err)
		}
		if method == "cash" {
			if _, _, err := paymentSvc.ConfirmCashPayment(ctx, b.ID, true); err != nil {
				t.Fatalf("ConfirmCashPayment customer failed: %v", err)
			}
			if _, both, err := paymentSvc.ConfirmCashPayment(ctx, b.ID, false); err != nil || !both {
				t.Fatalf("ConfirmCashPayment prof failed: %v, both=%v", err, both)
			}
			updated, err := bookingSvc.GetBooking(ctx, b.ID)
			if err != nil {
				t.Fatalf("GetBooking failed: %v", err)
			}
			return updated
		}
		completed, err := bookingSvc.AdvanceLifecycle(ctx, b.ID, booking.StatusCompleted, "")
		if err != nil {
			t.Fatalf("Complete failed: %v", err)
		}
		return completed
	}

	// Jobs 1-9 via AdvanceLifecycle, Job 10 via bilateral cash settlement: all 0% commission
	for i := 1; i <= 10; i++ {
		method := "upi"
		if i == 10 {
			method = "cash"
		}
		b := completeOneJob(booking.DurationHourly, 2, method)
		if b.WorkerPayout == nil {
			t.Fatalf("job %d: expected WorkerPayout to be populated", i)
		}
		if b.WorkerPayout.WorkerCommissionRate != 0.0 || b.WorkerPayout.WorkerCommission != 0 {
			t.Fatalf("job %d: expected 0%% commission, got rate=%v commission=%d",
				i, b.WorkerPayout.WorkerCommissionRate, b.WorkerPayout.WorkerCommission)
		}
		p, err := store.GetPROFByID(ctx, profID)
		if err != nil {
			t.Fatalf("GetPROFByID failed: %v", err)
		}
		if p.CompletedJobsCount != i {
			t.Fatalf("job %d: expected CompletedJobsCount=%d, got %d", i, i, p.CompletedJobsCount)
		}
	}

	// Job 11 (Hourly): 5% worker commission deduction
	b11 := completeOneJob(booking.DurationHourly, 2, "upi")
	if b11.WorkerPayout == nil || b11.WorkerPayout.WorkerCommissionRate != 0.05 || b11.WorkerPayout.WorkerCommission != 24 {
		t.Fatalf("job 11 hourly: expected 5%% rate and commission 24, got %+v", b11.WorkerPayout)
	}

	// Job 12 (Multi-Day): 4% worker commission deduction
	b12 := completeOneJob(booking.DurationMultiDay, 24, "upi")
	if b12.WorkerPayout == nil || b12.WorkerPayout.WorkerCommissionRate != 0.04 {
		t.Fatalf("job 12 multi_day: expected 4%% rate, got %+v", b12.WorkerPayout)
	}

	// Job 13 (WorkPass / recurring): 0% worker commission deduction
	b13 := completeOneJob(booking.DurationRecurring, 4, "upi")
	if b13.WorkerPayout == nil || b13.WorkerPayout.WorkerCommissionRate != 0.0 || b13.WorkerPayout.WorkerCommission != 0 {
		t.Fatalf("job 13 workpass: expected 0%% rate and 0 commission, got %+v", b13.WorkerPayout)
	}

	p, err := store.GetPROFByID(ctx, profID)
	if err != nil {
		t.Fatalf("GetPROFByID failed: %v", err)
	}
	if p.CompletedJobsCount != 13 {
		t.Fatalf("expected final CompletedJobsCount=13, got %d", p.CompletedJobsCount)
	}
}

func TestSafetyCoverAccountingSplit(t *testing.T) {
	for _, workers := range []int{1, 2, 3} {
		q := booking.CalculateQuote(249, 2, workers, booking.DurationHourly)
		wantSafety := 39 * workers
		wantUnderwriting := 18 * workers
		wantMargin := 21 * workers

		if q.SafetyCover != wantSafety {
			t.Errorf("workers=%d: SafetyCover = %d, want %d", workers, q.SafetyCover, wantSafety)
		}
		if q.SafetyUnderwritingPayable != wantUnderwriting {
			t.Errorf("workers=%d: SafetyUnderwritingPayable = %d, want %d", workers, q.SafetyUnderwritingPayable, wantUnderwriting)
		}
		if q.SafetyPlatformMargin != wantMargin {
			t.Errorf("workers=%d: SafetyPlatformMargin = %d, want %d", workers, q.SafetyPlatformMargin, wantMargin)
		}
		if q.SafetyUnderwritingPayable+q.SafetyPlatformMargin != q.SafetyCover {
			t.Errorf("workers=%d: %d + %d != %d", workers, q.SafetyUnderwritingPayable, q.SafetyPlatformMargin, q.SafetyCover)
		}
	}
}

func TestDynamicRateCardByDiscipline(t *testing.T) {
	ctx := context.Background()
	store := repository.NewMemoryStore()
	bookingSvc := service.NewBookingService(store, nil, nil, events.NewBus(nil))

	disciplines := []struct {
		tradeID   string
		tradeCode string
		tradeName string
		wantRate  int
	}{
		{"10000000-0000-0000-0000-000000000001", "TRADE_ELEC", "Electrician", 249},
		{"10000000-0000-0000-0000-000000000002", "TRADE_PLUMB", "Plumber", 249},
		{"10000000-0000-0000-0000-000000000003", "TRADE_CARP", "Carpenter", 279},
		{"10000000-0000-0000-0000-000000000004", "TRADE_PAINT", "Painter", 219},
		{"10000000-0000-0000-0000-000000000005", "TRADE_MASON", "Mason", 269},
		{"10000000-0000-0000-0000-000000000006", "TRADE_CLEAN", "Cleaner", 199},
		{"10000000-0000-0000-0000-000000000007", "TRADE_LOAD", "Loader / Shifting", 199},
		{"10000000-0000-0000-0000-000000000008", "TRADE_GEN", "General Labour", 169},
	}

	customerID := uuid.MustParse("00000000-0000-0000-0000-000000000001")

	for _, d := range disciplines {
		tid := uuid.MustParse(d.tradeID)

		// 1. Lookup by tradeID
		q, err := bookingSvc.GetQuote(ctx, tid, 2, 1, booking.DurationHourly)
		if err != nil {
			t.Fatalf("%s GetQuote failed: %v", d.tradeCode, err)
		}
		if q.BaseWagePerUnit != d.wantRate || q.BaseWage != d.wantRate*2 {
			t.Errorf("%s GetQuote by ID: got rate=%d base=%d, want rate=%d base=%d",
				d.tradeCode, q.BaseWagePerUnit, q.BaseWage, d.wantRate, d.wantRate*2)
		}

		// 2. Lookup by tradeCode fallback when tradeID is Nil
		qCode, err := bookingSvc.GetQuoteForTrade(ctx, uuid.Nil, d.tradeCode, "", 2, 1, booking.DurationHourly)
		if err != nil {
			t.Fatalf("%s GetQuoteForTrade by code failed: %v", d.tradeCode, err)
		}
		if qCode.BaseWagePerUnit != d.wantRate {
			t.Errorf("%s GetQuoteForTrade by code: got rate=%d, want %d", d.tradeCode, qCode.BaseWagePerUnit, d.wantRate)
		}

		// 3. CreateBooking persists discipline rate and safety cover split
		b, err := bookingSvc.CreateBooking(ctx, service.CreateBookingInput{
			CustomerID:     customerID,
			TradeID:        tid,
			TradeName:      d.tradeName,
			ScheduledDate:  "2026-12-02",
			TimeSlot:       "09:00 AM - 11:00 AM",
			DurationType:   booking.DurationHourly,
			Hours:          2,
			WorkerCount:    1,
			AddressLine:    "Madhapur, Hyderabad",
			JobDescription: "Discipline rate test",
			PaymentMethod:  "cash",
		})
		if err != nil {
			t.Fatalf("%s CreateBooking failed: %v", d.tradeCode, err)
		}
		if b.Quote.BaseWagePerUnit != d.wantRate {
			t.Errorf("%s CreateBooking BaseWagePerUnit = %d, want %d", d.tradeCode, b.Quote.BaseWagePerUnit, d.wantRate)
		}
		if b.Quote.SafetyUnderwritingPayable != 18 || b.Quote.SafetyPlatformMargin != 21 {
			t.Errorf("%s CreateBooking safety split = (%d, %d), want (18, 21)",
				d.tradeCode, b.Quote.SafetyUnderwritingPayable, b.Quote.SafetyPlatformMargin)
		}
	}

	// 4. Unknown test UUID safely falls back to ₹249
	unknownID := uuid.New()
	qUnknown, err := bookingSvc.GetQuote(ctx, unknownID, 2, 1, booking.DurationHourly)
	if err != nil {
		t.Fatalf("unknown trade GetQuote failed: %v", err)
	}
	if qUnknown.BaseWagePerUnit != 249 || qUnknown.BaseWage != 498 {
		t.Errorf("unknown trade fallback: got rate=%d base=%d, want rate=249 base=498",
			qUnknown.BaseWagePerUnit, qUnknown.BaseWage)
	}

	// 5. Fallback by TradeName when TradeID is unknown
	bByName, err := bookingSvc.CreateBooking(ctx, service.CreateBookingInput{
		CustomerID:     customerID,
		TradeID:        uuid.New(),
		TradeName:      "General Labour",
		ScheduledDate:  "2026-12-02",
		TimeSlot:       "11:00 AM - 01:00 PM",
		DurationType:   booking.DurationHourly,
		Hours:          2,
		WorkerCount:    1,
		AddressLine:    "Kukatpally, Hyderabad",
		JobDescription: "Name fallback test",
		PaymentMethod:  "cash",
	})
	if err != nil {
		t.Fatalf("CreateBooking by name fallback failed: %v", err)
	}
	if bByName.Quote.BaseWagePerUnit != 169 {
		t.Errorf("CreateBooking name fallback: got rate=%d, want 169", bByName.Quote.BaseWagePerUnit)
	}

	// 6. CreateBooking with uuid.Nil + TradeCode populates resolved TradeID and TradeName
	bByCodeNilID, err := bookingSvc.CreateBooking(ctx, service.CreateBookingInput{
		CustomerID:     customerID,
		TradeID:        uuid.Nil,
		TradeCode:      "TRADE_CARP",
		ScheduledDate:  "2026-12-02",
		TimeSlot:       "02:00 PM - 04:00 PM",
		DurationType:   booking.DurationHourly,
		Hours:          2,
		WorkerCount:    1,
		AddressLine:    "Gachibowli, Hyderabad",
		JobDescription: "Code fallback populates TradeID",
		PaymentMethod:  "cash",
	})
	if err != nil {
		t.Fatalf("CreateBooking by code with uuid.Nil failed: %v", err)
	}
	wantCarpID := uuid.MustParse("10000000-0000-0000-0000-000000000003")
	if bByCodeNilID.TradeID != wantCarpID {
		t.Errorf("CreateBooking code fallback TradeID = %s, want %s", bByCodeNilID.TradeID, wantCarpID)
	}
	if bByCodeNilID.TradeName != "Carpenter" {
		t.Errorf("CreateBooking code fallback TradeName = %q, want %q", bByCodeNilID.TradeName, "Carpenter")
	}
	if bByCodeNilID.Quote.BaseWagePerUnit != 279 {
		t.Errorf("CreateBooking code fallback rate = %d, want 279", bByCodeNilID.Quote.BaseWagePerUnit)
	}
}

func TestCalculateQuoteNegativeRateClamped(t *testing.T) {
	q := booking.CalculateQuote(-150, 2, 1, booking.DurationHourly)
	if q.BaseWagePerUnit != 0 || q.BaseWage != 0 || q.PlatformFee != 0 {
		t.Errorf("expected negative rate clamped to 0, got rate=%d base=%d fee=%d",
			q.BaseWagePerUnit, q.BaseWage, q.PlatformFee)
	}
	if q.SafetyCover != 39 {
		t.Errorf("expected SafetyCover=39, got %d", q.SafetyCover)
	}
}

func TestConcurrentJobCompletionSingleIncrement(t *testing.T) {
	ctx := context.Background()
	store := repository.NewMemoryStore()
	bus := events.NewBus(nil)
	paymentSvc := service.NewPaymentService(store, nil, nil, bus)
	bookingSvc := service.NewBookingService(store, nil, paymentSvc, bus)

	profID := uuid.New()
	tradeID := uuid.MustParse("10000000-0000-0000-0000-000000000001")
	customerID := uuid.New()

	if err := store.CreatePROF(ctx, &prof.ProfProfile{
		ID:          profID,
		UserID:      uuid.New(),
		Name:        "Concurrent Prof",
		TradeID:     tradeID,
		KYCStatus:   prof.KYCVerified,
		IsAvailable: true,
	}); err != nil {
		t.Fatalf("CreatePROF failed: %v", err)
	}

	b, err := bookingSvc.CreateBooking(ctx, service.CreateBookingInput{
		CustomerID:     customerID,
		TradeID:        tradeID,
		TradeName:      "Electrician",
		ScheduledDate:  "2026-12-02",
		TimeSlot:       "09:00 AM - 11:00 AM",
		DurationType:   booking.DurationHourly,
		Hours:          2,
		WorkerCount:    1,
		AddressLine:    "Hyderabad",
		JobDescription: "Concurrency test",
		PaymentMethod:  "cash",
	})
	if err != nil {
		t.Fatalf("CreateBooking failed: %v", err)
	}
	if _, err := bookingSvc.ClaimBooking(ctx, b.ID, profID); err != nil {
		t.Fatalf("ClaimBooking failed: %v", err)
	}
	if _, err := bookingSvc.AdvanceLifecycle(ctx, b.ID, booking.StatusEnRoute, ""); err != nil {
		t.Fatalf("EnRoute failed: %v", err)
	}
	if _, err := bookingSvc.AdvanceLifecycle(ctx, b.ID, booking.StatusArrived, ""); err != nil {
		t.Fatalf("Arrived failed: %v", err)
	}
	if _, err := bookingSvc.AdvanceLifecycle(ctx, b.ID, booking.StatusInProgress, b.CheckinOTP); err != nil {
		t.Fatalf("Checkin failed: %v", err)
	}

	// Pre-confirm customer cash so prof cash confirmation triggers completion concurrently
	// with AdvanceLifecycle(StatusCompleted) calls.
	if _, _, err := paymentSvc.ConfirmCashPayment(ctx, b.ID, true); err != nil {
		t.Fatalf("ConfirmCashPayment customer failed: %v", err)
	}

	const goroutines = 8
	var wg sync.WaitGroup
	wg.Add(goroutines)
	for i := 0; i < goroutines; i++ {
		go func(idx int) {
			defer wg.Done()
			if idx%2 == 0 {
				_, _ = bookingSvc.AdvanceLifecycle(ctx, b.ID, booking.StatusCompleted, "")
			} else {
				_, _, _ = paymentSvc.ConfirmCashPayment(ctx, b.ID, false)
			}
		}(i)
	}
	wg.Wait()

	p, err := store.GetPROFByID(ctx, profID)
	if err != nil {
		t.Fatalf("GetPROFByID failed: %v", err)
	}
	if p.CompletedJobsCount != 1 {
		t.Fatalf("expected CompletedJobsCount=1 after concurrent completions, got %d", p.CompletedJobsCount)
	}
}
