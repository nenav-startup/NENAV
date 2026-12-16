package repository

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/audit"
	"github.com/nenav/nenav/backend/internal/domain/booking"
	"github.com/nenav/nenav/backend/internal/domain/identity"
	"github.com/nenav/nenav/backend/internal/domain/inventory"
	"github.com/nenav/nenav/backend/internal/domain/organisation"
	"github.com/nenav/nenav/backend/internal/domain/payment"
	"github.com/nenav/nenav/backend/internal/domain/privacy"
	"github.com/nenav/nenav/backend/internal/domain/prof"
	"github.com/nenav/nenav/backend/internal/domain/support"
)

var (
	ErrNotFound = errors.New("record not found")
)

// AdminMetrics holds aggregated marketplace metrics for admin operations.
type AdminMetrics struct {
	TotalUsers        int       `json:"total_users"`
	ActiveUsers       int       `json:"active_users"`
	TotalProfs        int       `json:"total_profs"`
	VerifiedProfs     int       `json:"verified_profs"`
	AvailableProfs    int       `json:"available_profs"`
	TotalBookings     int       `json:"total_bookings"`
	ActiveBookings    int       `json:"active_bookings"`
	CompletedBookings int       `json:"completed_bookings"`
	CancelledBookings int       `json:"cancelled_bookings"`
	DisputedBookings  int       `json:"disputed_bookings"`
	TotalRevenueINR   int64     `json:"total_revenue_inr"`
	OpenDisputes      int       `json:"open_disputes"`
	ResolvedDisputes  int       `json:"resolved_disputes"`
	GeneratedAt       time.Time `json:"generated_at"`
}

// Store defines all data access methods across NENAV domains.
type Store interface {
	// Identity & Auth
	CreateUser(ctx context.Context, u *identity.User) error
	GetUserByID(ctx context.Context, id uuid.UUID) (*identity.User, error)
	GetUserByPhone(ctx context.Context, countryCode, phone string) (*identity.User, error)
	CreateOTP(ctx context.Context, otp *identity.OTPRequest) error
	GetLatestOTP(ctx context.Context, countryCode, phone string) (*identity.OTPRequest, error)
	UpdateOTP(ctx context.Context, otp *identity.OTPRequest) error
	CreateSession(ctx context.Context, s *identity.Session) error
	GetSessionByTokenHash(ctx context.Context, tokenHash string) (*identity.Session, error)
	RevokeSession(ctx context.Context, id uuid.UUID) error

	// Prof & Trades
	GetTradeByID(ctx context.Context, id uuid.UUID) (*prof.Trade, error)
	GetTradeByCodeOrName(ctx context.Context, codeOrName string) (*prof.Trade, error)
	ListPROFs(ctx context.Context) ([]prof.ProfProfile, error)
	GetPROFByID(ctx context.Context, id uuid.UUID) (*prof.ProfProfile, error)
	GetPROFByUserID(ctx context.Context, userID uuid.UUID) (*prof.ProfProfile, error)
	UpdatePROF(ctx context.Context, p *prof.ProfProfile) error
	CreatePROF(ctx context.Context, p *prof.ProfProfile) error
	IncrementPROFCompletedJobs(ctx context.Context, profID uuid.UUID) (int, error)
	SearchPROFs(ctx context.Context, lat, lon, radiusKm float64, tradeID uuid.UUID) ([]prof.ProfProfile, error)

	// Bookings
	CreateBooking(ctx context.Context, b *booking.Booking) error
	GetBookingByID(ctx context.Context, id uuid.UUID) (*booking.Booking, error)
	GetBookingByReference(ctx context.Context, ref string) (*booking.Booking, error)
	ListBookingsByCustomer(ctx context.Context, customerID uuid.UUID) ([]booking.Booking, error)
	ListStuckBookings(ctx context.Context, threshold time.Duration) ([]booking.Booking, error)
	ListBookingsByProf(ctx context.Context, profID uuid.UUID) ([]booking.Booking, error)
	ListAllBookings(ctx context.Context) ([]booking.Booking, error)
	UpdateBooking(ctx context.Context, b *booking.Booking) error
	CompleteBooking(ctx context.Context, bookingID uuid.UUID, completedAt time.Time) (*booking.Booking, bool, error)

	// Payments
	CreatePayment(ctx context.Context, p *payment.Payment) error
	GetPaymentByID(ctx context.Context, id uuid.UUID) (*payment.Payment, error)
	GetPaymentByBookingID(ctx context.Context, bookingID uuid.UUID) (*payment.Payment, error)
	GetPaymentByIdempotency(ctx context.Context, key string) (*payment.Payment, error)
	UpdatePayment(ctx context.Context, p *payment.Payment) error

	// Disputes & Support
	CreateDispute(ctx context.Context, d *support.Dispute) error
	GetDisputeByID(ctx context.Context, id uuid.UUID) (*support.Dispute, error)
	ListDisputes(ctx context.Context) ([]support.Dispute, error)
	UpdateDispute(ctx context.Context, d *support.Dispute) error

	// DPDP Privacy & Compliance
	RecordConsent(ctx context.Context, record *privacy.ConsentRecord) error
	GetActiveConsents(ctx context.Context, userID uuid.UUID) (map[privacy.ConsentPurpose]bool, error)
	GetConsentHistory(ctx context.Context, userID uuid.UUID) ([]privacy.ConsentRecord, error)
	CreateDSR(ctx context.Context, dsr *privacy.DataSubjectRequest) error
	GetDSRByID(ctx context.Context, id uuid.UUID) (*privacy.DataSubjectRequest, error)
	ListDSRsByUser(ctx context.Context, userID uuid.UUID) ([]privacy.DataSubjectRequest, error)
	ListPendingDSRs(ctx context.Context) ([]privacy.DataSubjectRequest, error)
	UpdateDSR(ctx context.Context, dsr *privacy.DataSubjectRequest) error
	AnonymizeUserPII(ctx context.Context, userID uuid.UUID) error
	CreateGrievance(ctx context.Context, g *privacy.Grievance) error
	GetGrievanceByID(ctx context.Context, id uuid.UUID) (*privacy.Grievance, error)
	ListGrievancesByUser(ctx context.Context, userID uuid.UUID) ([]privacy.Grievance, error)
	UpdateGrievance(ctx context.Context, g *privacy.Grievance) error

	// DPDP Retention, Nominees, & Breaches
	PurgeExpiredOTPs(ctx context.Context) (int64, error)
	PurgeExpiredSessions(ctx context.Context) (int64, error)
	SaveNominee(ctx context.Context, n *privacy.Nominee) error
	GetNomineeByUserID(ctx context.Context, userID uuid.UUID) (*privacy.Nominee, error)
	RevokeNominee(ctx context.Context, userID uuid.UUID) error
	RecordBreach(ctx context.Context, b *privacy.DataBreach) error
	ListBreaches(ctx context.Context) ([]privacy.DataBreach, error)
	UpdateBreach(ctx context.Context, b *privacy.DataBreach) error

	// Admin & Ops Metrics
	GetAdminMetrics(ctx context.Context) (*AdminMetrics, error)

	// Financial Ledger, Refunds, Payouts & Cancellation Fees
	CreateRefund(ctx context.Context, r *payment.Refund) error
	ListRefundsByBooking(ctx context.Context, bookingID uuid.UUID) ([]payment.Refund, error)
	PostDoubleEntry(ctx context.Context, bookingID *uuid.UUID, idempotencyKey string, debitOwnerType string, debitOwnerID *uuid.UUID, creditOwnerType string, creditOwnerID *uuid.UUID, amountPaise int64, description string) error
	ListLedgerEntriesByOwner(ctx context.Context, ownerType string, ownerID *uuid.UUID) ([]payment.LedgerEntry, int64, error)
	CreatePayout(ctx context.Context, p *payment.Payout) error
	GetPayoutByBookingID(ctx context.Context, bookingID uuid.UUID) (*payment.Payout, error)
	ListPayouts(ctx context.Context) ([]payment.Payout, error)
	ListPayoutsByProf(ctx context.Context, profID uuid.UUID) ([]payment.Payout, error)
	ListDuePayouts(ctx context.Context, asOf time.Time) ([]payment.Payout, error)
	UpdatePayout(ctx context.Context, p *payment.Payout) error
	RecordCancellationFee(ctx context.Context, fee *payment.CancellationFee) error

	// WorkPass Subscriptions
	CreateWorkPass(ctx context.Context, wp *booking.WorkPass) error
	GetActiveWorkPassByUser(ctx context.Context, userID uuid.UUID) (*booking.WorkPass, error)
	ListWorkPassesByUser(ctx context.Context, userID uuid.UUID) ([]booking.WorkPass, error)
	UpdateWorkPass(ctx context.Context, wp *booking.WorkPass) error

	// Append-Only Security & Operations Audit Log
	RecordAudit(ctx context.Context, rec *audit.Record) error
	ListAuditLogs(ctx context.Context, limit int) ([]audit.Record, error)

	// Multi-Tenant Organisations, Branches & Scoped Memberships
	CreateOrganisation(ctx context.Context, org *organisation.Organisation) error
	GetOrganisationByID(ctx context.Context, id uuid.UUID) (*organisation.Organisation, error)
	ListOrganisationsByUser(ctx context.Context, userID uuid.UUID) ([]organisation.Organisation, error)
	ListAllOrganisations(ctx context.Context) ([]organisation.Organisation, error)
	CreateBranch(ctx context.Context, br *organisation.Branch) error
	ListBranchesByOrg(ctx context.Context, orgID uuid.UUID) ([]organisation.Branch, error)
	AddMembership(ctx context.Context, mem *organisation.Membership) error
	GetMembership(ctx context.Context, orgID, userID uuid.UUID) (*organisation.Membership, error)
	ListMembershipsByOrg(ctx context.Context, orgID uuid.UUID) ([]organisation.Membership, error)

	// Inventory Ownership & Movement Ledger
	CreateInventoryItem(ctx context.Context, item *inventory.Item) error
	GetInventoryItemByID(ctx context.Context, id uuid.UUID) (*inventory.Item, error)
	ListInventoryItems(ctx context.Context, ownerType string, ownerOrgID *uuid.UUID) ([]inventory.Item, error)
	RecordInventoryMovement(ctx context.Context, mv *inventory.Movement) (*inventory.Item, error)
}

// MemoryStore provides a high-performance, thread-safe in-memory store for testing and fallback.
type MemoryStore struct {
	mu            sync.RWMutex
	users         map[uuid.UUID]*identity.User
	usersByPhone  map[string]*identity.User
	otps          map[string]*identity.OTPRequest
	sessions      map[string]*identity.Session
	profs         map[uuid.UUID]*prof.ProfProfile
	trades        map[uuid.UUID]*prof.Trade
	tradesByKey   map[string]*prof.Trade
	bookings      map[uuid.UUID]*booking.Booking
	payments      map[uuid.UUID]*payment.Payment
	paymentsByKey map[string]*payment.Payment
	disputes      map[uuid.UUID]*support.Dispute
	consents      []privacy.ConsentRecord
	dsrs          map[uuid.UUID]*privacy.DataSubjectRequest
	grievances    map[uuid.UUID]*privacy.Grievance
	accessLogs    []privacy.PrivacyAccessLog
	nominees      map[uuid.UUID]*privacy.Nominee
	breaches      map[uuid.UUID]*privacy.DataBreach
	refunds       map[uuid.UUID]*payment.Refund
	ledgerAccts   map[string]*payment.LedgerAccount
	ledgerEntries []payment.LedgerEntry
	ledgerIdem    map[string]bool
	payouts       map[uuid.UUID]*payment.Payout
	cancelFees    []payment.CancellationFee
	workpasses    map[uuid.UUID]*booking.WorkPass
	auditLogs     []audit.Record
	organisations map[uuid.UUID]*organisation.Organisation
	orgBranches   map[uuid.UUID]*organisation.Branch
	orgMembers    map[string]*organisation.Membership
	invItems      map[uuid.UUID]*inventory.Item
	invMovements  []inventory.Movement
}

// NewMemoryStore initializes an empty memory store with seed data.
func NewMemoryStore() *MemoryStore {
	m := &MemoryStore{
		users:         make(map[uuid.UUID]*identity.User),
		usersByPhone:  make(map[string]*identity.User),
		otps:          make(map[string]*identity.OTPRequest),
		sessions:      make(map[string]*identity.Session),
		profs:         make(map[uuid.UUID]*prof.ProfProfile),
		trades:        make(map[uuid.UUID]*prof.Trade),
		tradesByKey:   make(map[string]*prof.Trade),
		bookings:      make(map[uuid.UUID]*booking.Booking),
		payments:      make(map[uuid.UUID]*payment.Payment),
		paymentsByKey: make(map[string]*payment.Payment),
		disputes:      make(map[uuid.UUID]*support.Dispute),
		consents:      make([]privacy.ConsentRecord, 0),
		dsrs:          make(map[uuid.UUID]*privacy.DataSubjectRequest),
		grievances:    make(map[uuid.UUID]*privacy.Grievance),
		accessLogs:    make([]privacy.PrivacyAccessLog, 0),
		nominees:      make(map[uuid.UUID]*privacy.Nominee),
		breaches:      make(map[uuid.UUID]*privacy.DataBreach),
		refunds:       make(map[uuid.UUID]*payment.Refund),
		ledgerAccts:   make(map[string]*payment.LedgerAccount),
		ledgerEntries: make([]payment.LedgerEntry, 0),
		ledgerIdem:    make(map[string]bool),
		payouts:       make(map[uuid.UUID]*payment.Payout),
		cancelFees:    make([]payment.CancellationFee, 0),
		workpasses:    make(map[uuid.UUID]*booking.WorkPass),
		auditLogs:     make([]audit.Record, 0),
		organisations: make(map[uuid.UUID]*organisation.Organisation),
		orgBranches:   make(map[uuid.UUID]*organisation.Branch),
		orgMembers:    make(map[string]*organisation.Membership),
		invItems:      make(map[uuid.UUID]*inventory.Item),
		invMovements:  make([]inventory.Movement, 0),
	}
	m.seedDefaultData()
	return m
}

func (m *MemoryStore) seedDefaultData() {
	// Seed demo customer
	demoCustID := uuid.MustParse("00000000-0000-0000-0000-000000000001")
	demoCustomer := &identity.User{
		ID:               demoCustID,
		Phone:            "9876543210",
		PhoneCountryCode: "+91",
		DisplayName:      "Vikram Reddy",
		Role:             identity.RoleUser,
		Status:           identity.StatusActive,
		Locale:           "en-IN",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
	}
	m.users[demoCustID] = demoCustomer
	m.usersByPhone["+91:9876543210"] = demoCustomer

	// Seed 8 Trades with Verified PROFs in Hyderabad
	tradeElectrician := uuid.MustParse("10000000-0000-0000-0000-000000000001")
	tradePlumber := uuid.MustParse("10000000-0000-0000-0000-000000000002")
	tradeCarpenter := uuid.MustParse("10000000-0000-0000-0000-000000000003")
	tradePainter := uuid.MustParse("10000000-0000-0000-0000-000000000004")
	tradeMason := uuid.MustParse("10000000-0000-0000-0000-000000000005")
	tradeCleaner := uuid.MustParse("10000000-0000-0000-0000-000000000006")
	tradeLoader := uuid.MustParse("10000000-0000-0000-0000-000000000007")
	tradeGeneral := uuid.MustParse("10000000-0000-0000-0000-000000000008")

	seedTrades := []struct {
		trade   prof.Trade
		aliases []string
	}{
		{
			trade: prof.Trade{
				ID:              tradeElectrician,
				Code:            "TRADE_ELEC",
				Name:            "Electrician",
				BaseHourlyRate:  249,
				BaseHalfDayRate: 799,
				BaseFullDayRate: 1399,
				IsActive:        true,
			},
		},
		{
			trade: prof.Trade{
				ID:              tradePlumber,
				Code:            "TRADE_PLUMB",
				Name:            "Plumber",
				BaseHourlyRate:  249,
				BaseHalfDayRate: 799,
				BaseFullDayRate: 1399,
				IsActive:        true,
			},
		},
		{
			trade: prof.Trade{
				ID:              tradeCarpenter,
				Code:            "TRADE_CARP",
				Name:            "Carpenter",
				BaseHourlyRate:  279,
				BaseHalfDayRate: 899,
				BaseFullDayRate: 1499,
				IsActive:        true,
			},
		},
		{
			trade: prof.Trade{
				ID:              tradePainter,
				Code:            "TRADE_PAINT",
				Name:            "Painter",
				BaseHourlyRate:  219,
				BaseHalfDayRate: 699,
				BaseFullDayRate: 1199,
				IsActive:        true,
			},
		},
		{
			trade: prof.Trade{
				ID:              tradeMason,
				Code:            "TRADE_MASON",
				Name:            "Mason",
				BaseHourlyRate:  269,
				BaseHalfDayRate: 849,
				BaseFullDayRate: 1449,
				IsActive:        true,
			},
			aliases: []string{"Mason (Raj Mistri)"},
		},
		{
			trade: prof.Trade{
				ID:              tradeCleaner,
				Code:            "TRADE_CLEAN",
				Name:            "Cleaner",
				BaseHourlyRate:  199,
				BaseHalfDayRate: 649,
				BaseFullDayRate: 1099,
				IsActive:        true,
			},
		},
		{
			trade: prof.Trade{
				ID:              tradeLoader,
				Code:            "TRADE_LOAD",
				Name:            "Loader / Shifting",
				BaseHourlyRate:  199,
				BaseHalfDayRate: 649,
				BaseFullDayRate: 1099,
				IsActive:        true,
			},
			aliases: []string{"Loader / Unloader"},
		},
		{
			trade: prof.Trade{
				ID:              tradeGeneral,
				Code:            "TRADE_GEN",
				Name:            "General Labour",
				BaseHourlyRate:  169,
				BaseHalfDayRate: 549,
				BaseFullDayRate: 899,
				IsActive:        true,
			},
		},
	}

	for _, entry := range seedTrades {
		cp := entry.trade
		m.trades[cp.ID] = &cp
		m.tradesByKey[strings.ToUpper(cp.Code)] = &cp
		m.tradesByKey[strings.ToLower(cp.Name)] = &cp
		for _, alias := range entry.aliases {
			m.tradesByKey[strings.ToLower(alias)] = &cp
		}
	}

	seedProfs := []prof.ProfProfile{
		{
			ID:                  uuid.MustParse("20000000-0000-0000-0000-000000000001"),
			UserID:              uuid.New(),
			Name:                "Ramesh Naidu",
			Phone:               "9849012345",
			TradeID:             tradeElectrician,
			TradeName:           "Electrician",
			KYCStatus:           prof.KYCVerified,
			ExperienceYears:     8,
			Rating:              4.85,
			TotalReviews:        142,
			TotalJobs:           189,
			IsAvailable:         true,
			Latitude:            17.385044, // Charminar, Hyderabad
			Longitude:           78.486671,
			BadgePoliceVerified: true,
			BadgeSkillCertified: true,
			BadgeNenavPro:       true,
		},
		{
			ID:                  uuid.MustParse("20000000-0000-0000-0000-000000000002"),
			UserID:              uuid.New(),
			Name:                "Suresh Goud",
			Phone:               "9849012346",
			TradeID:             tradePlumber,
			TradeName:           "Plumber",
			KYCStatus:           prof.KYCVerified,
			ExperienceYears:     6,
			Rating:              4.72,
			TotalReviews:        98,
			TotalJobs:           125,
			IsAvailable:         true,
			Latitude:            17.440081, // Hitec City, Hyderabad
			Longitude:           78.348915,
			BadgePoliceVerified: true,
			BadgeSkillCertified: true,
			BadgeNenavPro:       true,
		},
		{
			ID:                  uuid.MustParse("20000000-0000-0000-0000-000000000003"),
			UserID:              uuid.New(),
			Name:                "Mahesh Chari",
			Phone:               "9849012347",
			TradeID:             tradeCarpenter,
			TradeName:           "Carpenter",
			KYCStatus:           prof.KYCVerified,
			ExperienceYears:     10,
			Rating:              4.90,
			TotalReviews:        210,
			TotalJobs:           264,
			IsAvailable:         true,
			Latitude:            17.439930, // Jubilee Hills, Hyderabad
			Longitude:           78.408282,
			BadgePoliceVerified: true,
			BadgeSkillCertified: true,
			BadgeNenavPro:       true,
		},
		{
			ID:                  uuid.MustParse("20000000-0000-0000-0000-000000000004"),
			UserID:              uuid.New(),
			Name:                "Kishore Yadav",
			Phone:               "9849012348",
			TradeID:             tradePainter,
			TradeName:           "Painter",
			KYCStatus:           prof.KYCVerified,
			ExperienceYears:     5,
			Rating:              4.68,
			TotalReviews:        82,
			TotalJobs:           104,
			IsAvailable:         true,
			Latitude:            17.494793, // Kukatpally, Hyderabad
			Longitude:           78.399643,
			BadgePoliceVerified: true,
			BadgeSkillCertified: false,
			BadgeNenavPro:       false,
		},
		{
			ID:                  uuid.MustParse("20000000-0000-0000-0000-000000000005"),
			UserID:              uuid.New(),
			Name:                "Balaraju M.",
			Phone:               "9849012349",
			TradeID:             tradeMason,
			TradeName:           "Mason",
			KYCStatus:           prof.KYCVerified,
			ExperienceYears:     12,
			Rating:              4.88,
			TotalReviews:        165,
			TotalJobs:           210,
			IsAvailable:         true,
			Latitude:            17.361564, // Dilsukhnagar, Hyderabad
			Longitude:           78.528435,
			BadgePoliceVerified: true,
			BadgeSkillCertified: true,
			BadgeNenavPro:       true,
		},
		{
			ID:                  uuid.MustParse("20000000-0000-0000-0000-000000000006"),
			UserID:              uuid.New(),
			Name:                "Anitha K.",
			Phone:               "9849012350",
			TradeID:             tradeCleaner,
			TradeName:           "Cleaner",
			KYCStatus:           prof.KYCVerified,
			ExperienceYears:     4,
			Rating:              4.92,
			TotalReviews:        114,
			TotalJobs:           148,
			IsAvailable:         true,
			Latitude:            17.437462, // Banjara Hills, Hyderabad
			Longitude:           78.448288,
			BadgePoliceVerified: true,
			BadgeSkillCertified: true,
			BadgeNenavPro:       true,
		},
		{
			ID:                  uuid.MustParse("20000000-0000-0000-0000-000000000007"),
			UserID:              uuid.New(),
			Name:                "Venkat Rao",
			Phone:               "9849012351",
			TradeID:             tradeLoader,
			TradeName:           "Loader / Unloader",
			KYCStatus:           prof.KYCVerified,
			ExperienceYears:     7,
			Rating:              4.78,
			TotalReviews:        90,
			TotalJobs:           115,
			IsAvailable:         true,
			Latitude:            17.443500, // Secunderabad
			Longitude:           78.498300,
			BadgePoliceVerified: true,
			BadgeSkillCertified: false,
			BadgeNenavPro:       false,
		},
		{
			ID:                  uuid.MustParse("20000000-0000-0000-0000-000000000008"),
			UserID:              uuid.New(),
			Name:                "Mallesh T.",
			Phone:               "9849012352",
			TradeID:             tradeGeneral,
			TradeName:           "General Labour",
			KYCStatus:           prof.KYCVerified,
			ExperienceYears:     3,
			Rating:              4.65,
			TotalReviews:        72,
			TotalJobs:           95,
			IsAvailable:         true,
			Latitude:            17.398400, // Mehdipatnam
			Longitude:           78.438200,
			BadgePoliceVerified: true,
			BadgeSkillCertified: false,
			BadgeNenavPro:       false,
		},
	}

	for _, p := range seedProfs {
		cp := p
		m.profs[cp.ID] = &cp
	}
}

// Implementations for Store methods:

func (m *MemoryStore) CreateUser(ctx context.Context, u *identity.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.users[u.ID] = u
	m.usersByPhone[u.PhoneCountryCode+":"+u.Phone] = u
	return nil
}

func (m *MemoryStore) GetUserByID(ctx context.Context, id uuid.UUID) (*identity.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.users[id]
	if !ok {
		return nil, ErrNotFound
	}
	return u, nil
}

func (m *MemoryStore) GetUserByPhone(ctx context.Context, countryCode, phone string) (*identity.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	u, ok := m.usersByPhone[countryCode+":"+phone]
	if !ok {
		return nil, ErrNotFound
	}
	return u, nil
}

func (m *MemoryStore) CreateOTP(ctx context.Context, otp *identity.OTPRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.otps[otp.PhoneCountryCode+":"+otp.Phone] = otp
	return nil
}

func (m *MemoryStore) GetLatestOTP(ctx context.Context, countryCode, phone string) (*identity.OTPRequest, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	otp, ok := m.otps[countryCode+":"+phone]
	if !ok {
		return nil, ErrNotFound
	}
	return otp, nil
}

func (m *MemoryStore) UpdateOTP(ctx context.Context, otp *identity.OTPRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.otps[otp.PhoneCountryCode+":"+otp.Phone] = otp
	return nil
}

func (m *MemoryStore) CreateSession(ctx context.Context, s *identity.Session) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessions[s.TokenHash] = s
	return nil
}

func (m *MemoryStore) GetSessionByTokenHash(ctx context.Context, tokenHash string) (*identity.Session, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.sessions[tokenHash]
	if !ok {
		return nil, ErrNotFound
	}
	return s, nil
}

func (m *MemoryStore) RevokeSession(ctx context.Context, id uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	for _, s := range m.sessions {
		if s.ID == id {
			s.RevokedAt = &now
			return nil
		}
	}
	return ErrNotFound
}

func (m *MemoryStore) GetTradeByID(ctx context.Context, id uuid.UUID) (*prof.Trade, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.trades[id]
	if !ok || !t.IsActive {
		return nil, ErrNotFound
	}
	cp := *t
	return &cp, nil
}

func (m *MemoryStore) GetTradeByCodeOrName(ctx context.Context, codeOrName string) (*prof.Trade, error) {
	trimmed := strings.TrimSpace(codeOrName)
	if trimmed == "" {
		return nil, ErrNotFound
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if t, ok := m.tradesByKey[strings.ToUpper(trimmed)]; ok && t.IsActive {
		cp := *t
		return &cp, nil
	}
	if t, ok := m.tradesByKey[strings.ToLower(trimmed)]; ok && t.IsActive {
		cp := *t
		return &cp, nil
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) ListPROFs(ctx context.Context) ([]prof.ProfProfile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []prof.ProfProfile
	for _, p := range m.profs {
		list = append(list, *p)
	}
	return list, nil
}

func (m *MemoryStore) SearchPROFs(ctx context.Context, lat, lon, radiusKm float64, tradeID uuid.UUID) ([]prof.ProfProfile, error) {
	m.mu.RLock()
	var list []prof.ProfProfile
	for _, p := range m.profs {
		list = append(list, *p)
	}
	m.mu.RUnlock()
	return prof.RankPROFs(list, tradeID, lat, lon, radiusKm), nil
}

func (m *MemoryStore) GetPROFByID(ctx context.Context, id uuid.UUID) (*prof.ProfProfile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.profs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return p, nil
}

func (m *MemoryStore) GetPROFByUserID(ctx context.Context, userID uuid.UUID) (*prof.ProfProfile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, p := range m.profs {
		if p.UserID == userID {
			return p, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) UpdatePROF(ctx context.Context, p *prof.ProfProfile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profs[p.ID] = p
	return nil
}

func (m *MemoryStore) CreatePROF(ctx context.Context, p *prof.ProfProfile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	pCopy := *p
	m.profs[pCopy.ID] = &pCopy
	return nil
}

func (m *MemoryStore) IncrementPROFCompletedJobs(ctx context.Context, profID uuid.UUID) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	p, ok := m.profs[profID]
	if !ok {
		return 0, ErrNotFound
	}
	p.CompletedJobsCount++
	p.UpdatedAt = time.Now()
	return p.CompletedJobsCount, nil
}

func (m *MemoryStore) CreateBooking(ctx context.Context, b *booking.Booking) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	bCopy := *b
	m.bookings[bCopy.ID] = &bCopy
	return nil
}

func (m *MemoryStore) GetBookingByID(ctx context.Context, id uuid.UUID) (*booking.Booking, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.bookings[id]
	if !ok {
		return nil, ErrNotFound
	}
	bCopy := *b
	return &bCopy, nil
}

func (m *MemoryStore) GetBookingByReference(ctx context.Context, ref string) (*booking.Booking, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, b := range m.bookings {
		if b.BookingReference == ref {
			bCopy := *b
			return &bCopy, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) ListBookingsByCustomer(ctx context.Context, customerID uuid.UUID) ([]booking.Booking, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []booking.Booking
	for _, b := range m.bookings {
		if b.CustomerID == customerID {
			list = append(list, *b)
		}
	}
	return list, nil
}

func (m *MemoryStore) ListStuckBookings(ctx context.Context, threshold time.Duration) ([]booking.Booking, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var stuck []booking.Booking
	cutoff := time.Now().Add(-threshold)
	for _, b := range m.bookings {
		if b.Status == booking.StatusSearching && b.CreatedAt.Before(cutoff) {
			stuck = append(stuck, *b)
		}
	}
	return stuck, nil
}

func (m *MemoryStore) ListBookingsByProf(ctx context.Context, profID uuid.UUID) ([]booking.Booking, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []booking.Booking
	for _, b := range m.bookings {
		if b.AssignedProfID != nil && *b.AssignedProfID == profID {
			list = append(list, *b)
		}
	}
	return list, nil
}

func (m *MemoryStore) ListAllBookings(ctx context.Context) ([]booking.Booking, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []booking.Booking
	for _, b := range m.bookings {
		list = append(list, *b)
	}
	return list, nil
}

func (m *MemoryStore) UpdateBooking(ctx context.Context, b *booking.Booking) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	bCopy := *b
	m.bookings[bCopy.ID] = &bCopy
	return nil
}

func (m *MemoryStore) CompleteBooking(ctx context.Context, bookingID uuid.UUID, completedAt time.Time) (*booking.Booking, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, ok := m.bookings[bookingID]
	if !ok {
		return nil, false, ErrNotFound
	}
	firstCompletion := b.CompletedAt == nil && b.Status != booking.StatusCompleted
	if !firstCompletion {
		bCopy := *b
		return &bCopy, false, nil
	}
	if b.AssignedProfID != nil {
		if p, profOK := m.profs[*b.AssignedProfID]; profOK {
			payout := booking.CalculateWorkerPayout(b.Quote.BaseWage, b.DurationType, b.Hours, p.CompletedJobsCount)
			b.WorkerPayout = &payout
			p.CompletedJobsCount++
			p.UpdatedAt = completedAt
		}
	}
	b.Status = booking.StatusCompleted
	b.PaymentStatus = "completed"
	b.CompletedAt = &completedAt
	b.UpdatedAt = completedAt
	bCopy := *b
	return &bCopy, true, nil
}

func (m *MemoryStore) CreatePayment(ctx context.Context, p *payment.Payment) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	pCopy := *p
	m.payments[pCopy.ID] = &pCopy
	if pCopy.IdempotencyKey != "" {
		m.paymentsByKey[pCopy.IdempotencyKey] = &pCopy
	}
	return nil
}

func (m *MemoryStore) GetPaymentByID(ctx context.Context, id uuid.UUID) (*payment.Payment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.payments[id]
	if !ok {
		return nil, ErrNotFound
	}
	pCopy := *p
	return &pCopy, nil
}

func (m *MemoryStore) GetPaymentByBookingID(ctx context.Context, bookingID uuid.UUID) (*payment.Payment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, p := range m.payments {
		if p.BookingID == bookingID {
			pCopy := *p
			return &pCopy, nil
		}
	}
	return nil, ErrNotFound
}

func (m *MemoryStore) GetPaymentByIdempotency(ctx context.Context, key string) (*payment.Payment, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.paymentsByKey[key]
	if !ok {
		return nil, ErrNotFound
	}
	pCopy := *p
	return &pCopy, nil
}

func (m *MemoryStore) UpdatePayment(ctx context.Context, p *payment.Payment) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	pCopy := *p
	m.payments[pCopy.ID] = &pCopy
	if pCopy.IdempotencyKey != "" {
		m.paymentsByKey[pCopy.IdempotencyKey] = &pCopy
	}
	return nil
}

func (m *MemoryStore) CreateDispute(ctx context.Context, d *support.Dispute) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.disputes[d.ID] = d
	return nil
}

func (m *MemoryStore) GetDisputeByID(ctx context.Context, id uuid.UUID) (*support.Dispute, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	d, ok := m.disputes[id]
	if !ok {
		return nil, ErrNotFound
	}
	return d, nil
}

func (m *MemoryStore) ListDisputes(ctx context.Context) ([]support.Dispute, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []support.Dispute
	for _, d := range m.disputes {
		list = append(list, *d)
	}
	return list, nil
}

func (m *MemoryStore) UpdateDispute(ctx context.Context, d *support.Dispute) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.disputes[d.ID] = d
	return nil
}

// ==========================================
// DPDP Privacy & Compliance Implementations
// ==========================================

func (m *MemoryStore) RecordConsent(ctx context.Context, record *privacy.ConsentRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if record.ID == uuid.Nil {
		record.ID = uuid.New()
	}
	if record.CreatedAt.IsZero() {
		record.CreatedAt = time.Now()
	}
	m.consents = append(m.consents, *record)
	return nil
}

func (m *MemoryStore) GetActiveConsents(ctx context.Context, userID uuid.UUID) (map[privacy.ConsentPurpose]bool, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	active := make(map[privacy.ConsentPurpose]bool)
	// Consents are append-only; process chronologically so later events overwrite earlier
	for _, c := range m.consents {
		if c.UserID == userID {
			active[c.Purpose] = (c.Status == privacy.StatusGranted)
		}
	}
	return active, nil
}

func (m *MemoryStore) GetConsentHistory(ctx context.Context, userID uuid.UUID) ([]privacy.ConsentRecord, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var history []privacy.ConsentRecord
	for _, c := range m.consents {
		if c.UserID == userID {
			history = append(history, c)
		}
	}
	return history, nil
}

func (m *MemoryStore) CreateDSR(ctx context.Context, dsr *privacy.DataSubjectRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if dsr.ID == uuid.Nil {
		dsr.ID = uuid.New()
	}
	now := time.Now()
	if dsr.CreatedAt.IsZero() {
		dsr.CreatedAt = now
	}
	dsr.UpdatedAt = now
	m.dsrs[dsr.ID] = dsr
	return nil
}

func (m *MemoryStore) GetDSRByID(ctx context.Context, id uuid.UUID) (*privacy.DataSubjectRequest, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	dsr, ok := m.dsrs[id]
	if !ok {
		return nil, ErrNotFound
	}
	return dsr, nil
}

func (m *MemoryStore) ListDSRsByUser(ctx context.Context, userID uuid.UUID) ([]privacy.DataSubjectRequest, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []privacy.DataSubjectRequest
	for _, d := range m.dsrs {
		if d.UserID == userID {
			list = append(list, *d)
		}
	}
	return list, nil
}

func (m *MemoryStore) ListPendingDSRs(ctx context.Context) ([]privacy.DataSubjectRequest, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []privacy.DataSubjectRequest
	for _, d := range m.dsrs {
		if d.Status == privacy.DSRStatusPending || d.Status == privacy.DSRStatusProcessing {
			list = append(list, *d)
		}
	}
	return list, nil
}

func (m *MemoryStore) UpdateDSR(ctx context.Context, dsr *privacy.DataSubjectRequest) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	dsr.UpdatedAt = time.Now()
	m.dsrs[dsr.ID] = dsr
	return nil
}

func (m *MemoryStore) AnonymizeUserPII(ctx context.Context, userID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	u, ok := m.users[userID]
	if !ok {
		return ErrNotFound
	}

	// Delete from phone lookup to prevent re-login
	delete(m.usersByPhone, u.PhoneCountryCode+u.Phone)

	// Anonymize PII fields under DPDP Section 12
	u.Phone = "0000000000"
	u.DisplayName = "Anonymized Data Subject"
	u.Email = nil
	u.Status = identity.StatusDeactivated
	u.UpdatedAt = time.Now()

	// Revoke active sessions immediately
	now := time.Now()
	for _, s := range m.sessions {
		if s.UserID == userID {
			s.RevokedAt = &now
		}
	}

	// Scrub prof details if applicable
	if p, ok := m.profs[userID]; ok {
		p.Name = "Anonymized Professional"
		p.Phone = "0000000000"
		p.IsAvailable = false
		p.UpdatedAt = now
	}

	return nil
}

func (m *MemoryStore) CreateGrievance(ctx context.Context, g *privacy.Grievance) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if g.ID == uuid.Nil {
		g.ID = uuid.New()
	}
	now := time.Now()
	if g.CreatedAt.IsZero() {
		g.CreatedAt = now
	}
	g.UpdatedAt = now
	m.grievances[g.ID] = g
	return nil
}

func (m *MemoryStore) GetGrievanceByID(ctx context.Context, id uuid.UUID) (*privacy.Grievance, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	g, ok := m.grievances[id]
	if !ok {
		return nil, ErrNotFound
	}
	return g, nil
}

func (m *MemoryStore) ListGrievancesByUser(ctx context.Context, userID uuid.UUID) ([]privacy.Grievance, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []privacy.Grievance
	for _, g := range m.grievances {
		if g.UserID == userID {
			list = append(list, *g)
		}
	}
	return list, nil
}

func (m *MemoryStore) UpdateGrievance(ctx context.Context, g *privacy.Grievance) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	g.UpdatedAt = time.Now()
	m.grievances[g.ID] = g
	return nil
}

// PurgeExpiredOTPs permanently deletes OTP challenges past their expiry under Section 8 data minimization.
func (m *MemoryStore) PurgeExpiredOTPs(ctx context.Context) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var purged int64
	now := time.Now()
	for key, otp := range m.otps {
		if now.After(otp.ExpiresAt) {
			delete(m.otps, key)
			purged++
		}
	}
	return purged, nil
}

// PurgeExpiredSessions revokes sessions that have passed their expiration timestamp.
func (m *MemoryStore) PurgeExpiredSessions(ctx context.Context) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var revokedCount int64
	now := time.Now()
	for _, s := range m.sessions {
		if now.After(s.ExpiresAt) && s.RevokedAt == nil {
			s.RevokedAt = &now
			revokedCount++
		}
	}
	return revokedCount, nil
}

// SaveNominee stores or updates a Section 14 nominee designation.
func (m *MemoryStore) SaveNominee(ctx context.Context, n *privacy.Nominee) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if n.ID == uuid.Nil {
		n.ID = uuid.New()
	}
	now := time.Now()
	if n.CreatedAt.IsZero() {
		n.CreatedAt = now
	}
	n.UpdatedAt = now
	m.nominees[n.UserID] = n
	return nil
}

// GetNomineeByUserID fetches an active nominee designation for a user.
func (m *MemoryStore) GetNomineeByUserID(ctx context.Context, userID uuid.UUID) (*privacy.Nominee, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	n, ok := m.nominees[userID]
	if !ok || n.Status != privacy.NomineeStatusActive {
		return nil, ErrNotFound
	}
	return n, nil
}

// RevokeNominee cancels an active Section 14 nominee designation.
func (m *MemoryStore) RevokeNominee(ctx context.Context, userID uuid.UUID) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	n, ok := m.nominees[userID]
	if !ok {
		return ErrNotFound
	}
	n.Status = privacy.NomineeStatusRevoked
	n.UpdatedAt = time.Now()
	return nil
}

// RecordBreach creates a new personal data breach record under DPDP Section 8(6).
func (m *MemoryStore) RecordBreach(ctx context.Context, b *privacy.DataBreach) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	now := time.Now()
	if b.CreatedAt.IsZero() {
		b.CreatedAt = now
	}
	b.UpdatedAt = now
	m.breaches[b.ID] = b
	return nil
}

// ListBreaches returns all recorded security and privacy incident records.
func (m *MemoryStore) ListBreaches(ctx context.Context) ([]privacy.DataBreach, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var list []privacy.DataBreach
	for _, b := range m.breaches {
		list = append(list, *b)
	}
	return list, nil
}

// UpdateBreach updates status, DPBI notification, or mitigation details for an incident.
func (m *MemoryStore) UpdateBreach(ctx context.Context, b *privacy.DataBreach) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	b.UpdatedAt = time.Now()
	m.breaches[b.ID] = b
	return nil
}

// GetAdminMetrics computes aggregated marketplace metrics from the in-memory store.
func (m *MemoryStore) GetAdminMetrics(ctx context.Context) (*AdminMetrics, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	metrics := &AdminMetrics{
		GeneratedAt: time.Now().UTC(),
	}

	for _, u := range m.users {
		metrics.TotalUsers++
		if u.Status == identity.StatusActive {
			metrics.ActiveUsers++
		}
	}

	for _, p := range m.profs {
		metrics.TotalProfs++
		if p.KYCStatus == prof.KYCVerified {
			metrics.VerifiedProfs++
		}
		if p.IsAvailable {
			metrics.AvailableProfs++
		}
	}

	for _, b := range m.bookings {
		metrics.TotalBookings++
		switch b.Status {
		case booking.StatusSearching, booking.StatusAssigned, booking.StatusEnRoute,
			booking.StatusArrived, booking.StatusInProgress, booking.StatusAdditionalWorkPending:
			metrics.ActiveBookings++
		case booking.StatusCompleted:
			metrics.CompletedBookings++
		case booking.StatusCancelled:
			metrics.CancelledBookings++
		case booking.StatusDisputed:
			metrics.DisputedBookings++
		}
	}

	for _, pay := range m.payments {
		if pay.Status == payment.StatusCaptured || pay.Status == payment.StatusEscrowed {
			metrics.TotalRevenueINR += int64(pay.Amount)
		}
	}

	for _, d := range m.disputes {
		switch d.Status {
		case support.StatusOpen, support.StatusUnderReview:
			metrics.OpenDisputes++
		case support.StatusResolved, support.StatusDismissed:
			metrics.ResolvedDisputes++
		}
	}

	return metrics, nil
}

func ledgerOwnerKey(ownerType string, ownerID *uuid.UUID) string {
	if ownerID == nil {
		return ownerType + ":global"
	}
	return ownerType + ":" + ownerID.String()
}

func (m *MemoryStore) getOrCreateLedgerAccountLocked(ownerType string, ownerID *uuid.UUID) *payment.LedgerAccount {
	key := ledgerOwnerKey(ownerType, ownerID)
	if acct, ok := m.ledgerAccts[key]; ok {
		return acct
	}
	now := time.Now()
	acct := &payment.LedgerAccount{
		ID:        uuid.New(),
		OwnerType: ownerType,
		OwnerID:   ownerID,
		Currency:  "INR",
		CreatedAt: now,
		UpdatedAt: now,
	}
	m.ledgerAccts[key] = acct
	return acct
}

// CreateRefund persists a payment reversal record.
func (m *MemoryStore) CreateRefund(ctx context.Context, r *payment.Refund) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r.ID == uuid.Nil {
		r.ID = uuid.New()
	}
	if r.CreatedAt.IsZero() {
		r.CreatedAt = time.Now()
	}
	rCopy := *r
	m.refunds[rCopy.ID] = &rCopy
	return nil
}

// ListRefundsByBooking returns all refund records associated with a booking.
func (m *MemoryStore) ListRefundsByBooking(ctx context.Context, bookingID uuid.UUID) ([]payment.Refund, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var list []payment.Refund
	for _, r := range m.refunds {
		if r.BookingID == bookingID {
			list = append(list, *r)
		}
	}
	return list, nil
}

// PostDoubleEntry atomically records matching debit and credit ledger lines idempotently.
func (m *MemoryStore) PostDoubleEntry(ctx context.Context, bookingID *uuid.UUID, idempotencyKey string, debitOwnerType string, debitOwnerID *uuid.UUID, creditOwnerType string, creditOwnerID *uuid.UUID, amountPaise int64, description string) error {
	if amountPaise <= 0 {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if idempotencyKey != "" && m.ledgerIdem[idempotencyKey] {
		return nil
	}

	debitAcct := m.getOrCreateLedgerAccountLocked(debitOwnerType, debitOwnerID)
	creditAcct := m.getOrCreateLedgerAccountLocked(creditOwnerType, creditOwnerID)
	groupID := uuid.New()
	now := time.Now()

	dr := payment.LedgerEntry{
		ID:                 uuid.New(),
		TransactionGroupID: groupID,
		AccountID:          debitAcct.ID,
		BookingID:          bookingID,
		EntryType:          payment.EntryDebit,
		AmountPaise:        amountPaise,
		Description:        description,
		IdempotencyKey:     idempotencyKey + "-dr",
		CreatedAt:          now,
	}
	cr := payment.LedgerEntry{
		ID:                 uuid.New(),
		TransactionGroupID: groupID,
		AccountID:          creditAcct.ID,
		BookingID:          bookingID,
		EntryType:          payment.EntryCredit,
		AmountPaise:        amountPaise,
		Description:        description,
		IdempotencyKey:     idempotencyKey + "-cr",
		CreatedAt:          now,
	}
	if idempotencyKey == "" {
		dr.IdempotencyKey = ""
		cr.IdempotencyKey = ""
	} else {
		m.ledgerIdem[idempotencyKey] = true
	}

	debitAcct.BalancePaise -= amountPaise
	debitAcct.UpdatedAt = now
	creditAcct.BalancePaise += amountPaise
	creditAcct.UpdatedAt = now
	m.ledgerEntries = append(m.ledgerEntries, dr, cr)
	return nil
}

// ListLedgerEntriesByOwner returns all ledger entries and the current paise balance for an owner account.
func (m *MemoryStore) ListLedgerEntriesByOwner(ctx context.Context, ownerType string, ownerID *uuid.UUID) ([]payment.LedgerEntry, int64, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	acct, ok := m.ledgerAccts[ledgerOwnerKey(ownerType, ownerID)]
	if !ok {
		return []payment.LedgerEntry{}, 0, nil
	}
	entries := make([]payment.LedgerEntry, 0)
	for _, e := range m.ledgerEntries {
		if e.AccountID == acct.ID {
			entries = append(entries, e)
		}
	}
	return entries, acct.BalancePaise, nil
}

// CreatePayout stores a scheduled or held worker payout record.
func (m *MemoryStore) CreatePayout(ctx context.Context, p *payment.Payout) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	now := time.Now()
	if p.CreatedAt.IsZero() {
		p.CreatedAt = now
	}
	p.UpdatedAt = now
	pCopy := *p
	m.payouts[pCopy.ID] = &pCopy
	return nil
}

// GetPayoutByBookingID retrieves the payout record for a booking.
func (m *MemoryStore) GetPayoutByBookingID(ctx context.Context, bookingID uuid.UUID) (*payment.Payout, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, p := range m.payouts {
		if p.BookingID == bookingID {
			pCopy := *p
			return &pCopy, nil
		}
	}
	return nil, ErrNotFound
}

// ListPayouts returns all payout records.
func (m *MemoryStore) ListPayouts(ctx context.Context) ([]payment.Payout, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]payment.Payout, 0, len(m.payouts))
	for _, p := range m.payouts {
		list = append(list, *p)
	}
	return list, nil
}

// ListPayoutsByProf returns payouts belonging to a given professional.
func (m *MemoryStore) ListPayoutsByProf(ctx context.Context, profID uuid.UUID) ([]payment.Payout, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]payment.Payout, 0)
	for _, p := range m.payouts {
		if p.ProfID == profID {
			list = append(list, *p)
		}
	}
	return list, nil
}

// ListDuePayouts returns scheduled payouts whose release time has passed.
func (m *MemoryStore) ListDuePayouts(ctx context.Context, asOf time.Time) ([]payment.Payout, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]payment.Payout, 0)
	for _, p := range m.payouts {
		if p.Status == payment.PayoutScheduled && !p.ReleaseAfter.After(asOf) {
			list = append(list, *p)
		}
	}
	return list, nil
}

// UpdatePayout modifies payout status or settlement reference.
func (m *MemoryStore) UpdatePayout(ctx context.Context, p *payment.Payout) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.payouts[p.ID]; !ok {
		return ErrNotFound
	}
	p.UpdatedAt = time.Now()
	pCopy := *p
	m.payouts[pCopy.ID] = &pCopy
	return nil
}

// RecordCancellationFee persists a cancellation fee or WorkPass waiver record.
func (m *MemoryStore) RecordCancellationFee(ctx context.Context, fee *payment.CancellationFee) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if fee.ID == uuid.Nil {
		fee.ID = uuid.New()
	}
	if fee.CreatedAt.IsZero() {
		fee.CreatedAt = time.Now()
	}
	m.cancelFees = append(m.cancelFees, *fee)
	return nil
}

// CreateWorkPass stores a customer WorkPass subscription.
func (m *MemoryStore) CreateWorkPass(ctx context.Context, wp *booking.WorkPass) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if wp.ID == uuid.Nil {
		wp.ID = uuid.New()
	}
	if wp.CreatedAt.IsZero() {
		wp.CreatedAt = time.Now()
	}
	wpCopy := *wp
	m.workpasses[wpCopy.ID] = &wpCopy
	return nil
}

// GetActiveWorkPassByUser finds a currently active, unexpired WorkPass for a customer.
func (m *MemoryStore) GetActiveWorkPassByUser(ctx context.Context, userID uuid.UUID) (*booking.WorkPass, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	now := time.Now()
	for _, wp := range m.workpasses {
		if wp.UserID == userID && wp.Status == booking.WorkPassStatusActive && !wp.ExpiresAt.Before(now) {
			wpCopy := *wp
			return &wpCopy, nil
		}
	}
	return nil, ErrNotFound
}

// ListWorkPassesByUser returns all WorkPass subscriptions belonging to a user.
func (m *MemoryStore) ListWorkPassesByUser(ctx context.Context, userID uuid.UUID) ([]booking.WorkPass, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]booking.WorkPass, 0)
	for _, wp := range m.workpasses {
		if wp.UserID == userID {
			list = append(list, *wp)
		}
	}
	return list, nil
}

// UpdateWorkPass persists status or renewal changes on a WorkPass.
func (m *MemoryStore) UpdateWorkPass(ctx context.Context, wp *booking.WorkPass) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.workpasses[wp.ID]; !ok {
		return ErrNotFound
	}
	wpCopy := *wp
	m.workpasses[wpCopy.ID] = &wpCopy
	return nil
}

// RecordAudit appends an immutable security or administrative audit entry.
func (m *MemoryStore) RecordAudit(ctx context.Context, rec *audit.Record) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if rec.ID == uuid.Nil {
		rec.ID = uuid.New()
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now()
	}
	m.auditLogs = append(m.auditLogs, *rec)
	return nil
}

// ListAuditLogs returns recent audit records (newest first).
func (m *MemoryStore) ListAuditLogs(ctx context.Context, limit int) ([]audit.Record, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if limit <= 0 {
		limit = 100
	}
	n := len(m.auditLogs)
	out := make([]audit.Record, 0, n)
	for i := n - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, m.auditLogs[i])
	}
	return out, nil
}

func orgMemberKey(orgID, userID uuid.UUID) string {
	return orgID.String() + ":" + userID.String()
}

// CreateOrganisation persists an organisation tenant record.
func (m *MemoryStore) CreateOrganisation(ctx context.Context, org *organisation.Organisation) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if org.ID == uuid.Nil {
		org.ID = uuid.New()
	}
	now := time.Now()
	if org.CreatedAt.IsZero() {
		org.CreatedAt = now
	}
	org.UpdatedAt = now
	if org.KYCStatus == "" {
		org.KYCStatus = "pending"
	}
	if org.Status == "" {
		org.Status = "active"
	}
	oCopy := *org
	m.organisations[oCopy.ID] = &oCopy
	return nil
}

// GetOrganisationByID retrieves an organisation by UUID.
func (m *MemoryStore) GetOrganisationByID(ctx context.Context, id uuid.UUID) (*organisation.Organisation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	o, ok := m.organisations[id]
	if !ok {
		return nil, ErrNotFound
	}
	oCopy := *o
	return &oCopy, nil
}

// ListOrganisationsByUser returns organisations where the user holds an active membership.
func (m *MemoryStore) ListOrganisationsByUser(ctx context.Context, userID uuid.UUID) ([]organisation.Organisation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]organisation.Organisation, 0)
	for _, mem := range m.orgMembers {
		if mem.UserID == userID && mem.Status == "active" {
			if o, ok := m.organisations[mem.OrganisationID]; ok {
				list = append(list, *o)
			}
		}
	}
	return list, nil
}

// ListAllOrganisations returns all organisations (admin only).
func (m *MemoryStore) ListAllOrganisations(ctx context.Context) ([]organisation.Organisation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]organisation.Organisation, 0, len(m.organisations))
	for _, o := range m.organisations {
		list = append(list, *o)
	}
	return list, nil
}

// CreateBranch adds a branch to an organisation.
func (m *MemoryStore) CreateBranch(ctx context.Context, br *organisation.Branch) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if br.ID == uuid.Nil {
		br.ID = uuid.New()
	}
	if br.CreatedAt.IsZero() {
		br.CreatedAt = time.Now()
	}
	if br.City == "" {
		br.City = "Hyderabad"
	}
	bCopy := *br
	m.orgBranches[bCopy.ID] = &bCopy
	return nil
}

// ListBranchesByOrg returns all branches belonging to an organisation.
func (m *MemoryStore) ListBranchesByOrg(ctx context.Context, orgID uuid.UUID) ([]organisation.Branch, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]organisation.Branch, 0)
	for _, b := range m.orgBranches {
		if b.OrganisationID == orgID {
			list = append(list, *b)
		}
	}
	return list, nil
}

// AddMembership assigns or updates a user's scoped role inside an organisation.
func (m *MemoryStore) AddMembership(ctx context.Context, mem *organisation.Membership) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if mem.ID == uuid.Nil {
		mem.ID = uuid.New()
	}
	now := time.Now()
	if mem.CreatedAt.IsZero() {
		mem.CreatedAt = now
	}
	mem.UpdatedAt = now
	if mem.Status == "" {
		mem.Status = "active"
	}
	mCopy := *mem
	m.orgMembers[orgMemberKey(mem.OrganisationID, mem.UserID)] = &mCopy
	return nil
}

// GetMembership fetches an active membership for a user in a specific organisation.
func (m *MemoryStore) GetMembership(ctx context.Context, orgID, userID uuid.UUID) (*organisation.Membership, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	mem, ok := m.orgMembers[orgMemberKey(orgID, userID)]
	if !ok || mem.Status != "active" {
		return nil, ErrNotFound
	}
	mCopy := *mem
	return &mCopy, nil
}

// ListMembershipsByOrg returns all members of an organisation.
func (m *MemoryStore) ListMembershipsByOrg(ctx context.Context, orgID uuid.UUID) ([]organisation.Membership, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]organisation.Membership, 0)
	for _, mem := range m.orgMembers {
		if mem.OrganisationID == orgID {
			list = append(list, *mem)
		}
	}
	return list, nil
}

// CreateInventoryItem persists a NENAV-owned or agency-owned stock item.
func (m *MemoryStore) CreateInventoryItem(ctx context.Context, item *inventory.Item) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if item.ID == uuid.Nil {
		item.ID = uuid.New()
	}
	now := time.Now()
	if item.CreatedAt.IsZero() {
		item.CreatedAt = now
	}
	item.UpdatedAt = now
	if item.Unit == "" {
		item.Unit = "unit"
	}
	iCopy := *item
	m.invItems[iCopy.ID] = &iCopy
	return nil
}

// GetInventoryItemByID fetches an inventory item by UUID.
func (m *MemoryStore) GetInventoryItemByID(ctx context.Context, id uuid.UUID) (*inventory.Item, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	it, ok := m.invItems[id]
	if !ok {
		return nil, ErrNotFound
	}
	iCopy := *it
	return &iCopy, nil
}

// ListInventoryItems filters stock by owner_type and/or owner_org_id.
func (m *MemoryStore) ListInventoryItems(ctx context.Context, ownerType string, ownerOrgID *uuid.UUID) ([]inventory.Item, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]inventory.Item, 0)
	for _, it := range m.invItems {
		if ownerType != "" && it.OwnerType != ownerType {
			continue
		}
		if ownerOrgID != nil && (it.OwnerOrgID == nil || *it.OwnerOrgID != *ownerOrgID) {
			continue
		}
		list = append(list, *it)
	}
	return list, nil
}

// RecordInventoryMovement atomically adjusts item stock and records an immutable movement.
func (m *MemoryStore) RecordInventoryMovement(ctx context.Context, mv *inventory.Movement) (*inventory.Item, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	it, ok := m.invItems[mv.ItemID]
	if !ok {
		return nil, ErrNotFound
	}
	switch mv.MovementType {
	case inventory.MoveReceipt, inventory.MoveReturn, inventory.MoveAdjustment:
		it.Quantity += mv.Quantity
	case inventory.MoveIssue, inventory.MoveConsume:
		if it.Quantity < mv.Quantity {
			return nil, inventory.ErrInsufficientStock
		}
		it.Quantity -= mv.Quantity
	default:
		return nil, inventory.ErrInvalidMovementType
	}
	it.UpdatedAt = time.Now()
	if mv.ID == uuid.Nil {
		mv.ID = uuid.New()
	}
	if mv.CreatedAt.IsZero() {
		mv.CreatedAt = it.UpdatedAt
	}
	mv.OwnerType = it.OwnerType
	mv.OwnerOrgID = it.OwnerOrgID
	m.invMovements = append(m.invMovements, *mv)
	iCopy := *it
	return &iCopy, nil
}

