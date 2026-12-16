package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/nenav/nenav/backend/internal/domain/prof"
)

// AlgorithmsClient calls the Python FastAPI algorithms service (/internal/v1/matching/rank).
type AlgorithmsClient struct {
	baseURL    string
	httpClient *http.Client
}

func NewAlgorithmsClient(baseURL string) *AlgorithmsClient {
	trimmed := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if trimmed == "" {
		return nil
	}
	return &AlgorithmsClient{
		baseURL:    trimmed,
		httpClient: &http.Client{Timeout: 2500 * time.Millisecond},
	}
}

type algoCandidate struct {
	ProfID              string  `json:"prof_id"`
	Latitude            float64 `json:"latitude"`
	Longitude           float64 `json:"longitude"`
	Rating              float64 `json:"rating"`
	ExperienceYears     int     `json:"experience_years"`
	IsAvailable         bool    `json:"is_available"`
	KYCVerified         bool    `json:"kyc_verified"`
	BadgePoliceVerified bool    `json:"badge_police_verified"`
	BadgeSkillCertified bool    `json:"badge_skill_certified"`
	BadgeNenavPro       bool    `json:"badge_nenav_pro"`
}

type algoRankRequest struct {
	CustomerLat float64         `json:"customer_lat"`
	CustomerLon float64         `json:"customer_lon"`
	MaxRadiusKm float64         `json:"max_radius_km"`
	Candidates  []algoCandidate `json:"candidates"`
}

type algoRankResponse struct {
	Ranked []struct {
		ProfID     string  `json:"prof_id"`
		DistanceKm float64 `json:"distance_km"`
		Score      float64 `json:"score"`
	} `json:"ranked"`
}

// RankCandidates delegates candidate ranking to the algorithms service and maps scores back to ProfProfile.
func (c *AlgorithmsClient) RankCandidates(ctx context.Context, custLat, custLon, maxRadiusKm float64, candidates []prof.ProfProfile) ([]prof.ProfProfile, error) {
	if c == nil || len(candidates) == 0 {
		return candidates, nil
	}

	byID := make(map[string]prof.ProfProfile, len(candidates))
	reqCandidates := make([]algoCandidate, 0, len(candidates))
	for _, p := range candidates {
		idStr := p.ID.String()
		byID[idStr] = p
		reqCandidates = append(reqCandidates, algoCandidate{
			ProfID:              idStr,
			Latitude:            p.Latitude,
			Longitude:           p.Longitude,
			Rating:              p.Rating,
			ExperienceYears:     p.ExperienceYears,
			IsAvailable:         p.IsAvailable,
			KYCVerified:         p.KYCStatus == prof.KYCVerified,
			BadgePoliceVerified: p.BadgePoliceVerified,
			BadgeSkillCertified: p.BadgeSkillCertified,
			BadgeNenavPro:       p.BadgeNenavPro,
		})
	}

	payload, _ := json.Marshal(algoRankRequest{
		CustomerLat: custLat,
		CustomerLon: custLon,
		MaxRadiusKm: maxRadiusKm,
		Candidates:  reqCandidates,
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/v1/matching/rank", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("algorithms rank call: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("algorithms rank unexpected status %d", resp.StatusCode)
	}

	var out algoRankResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, fmt.Errorf("decode algorithms rank: %w", err)
	}

	ranked := make([]prof.ProfProfile, 0, len(out.Ranked))
	for _, item := range out.Ranked {
		if _, err := uuid.Parse(item.ProfID); err != nil {
			continue
		}
		if p, ok := byID[item.ProfID]; ok {
			p.DistanceKm = item.DistanceKm
			p.Score = item.Score
			ranked = append(ranked, p)
		}
	}
	return ranked, nil
}
