package admission

import "time"

type AdmissionStatus string

const (
	StatusPending  AdmissionStatus = "pending"
	StatusApproved AdmissionStatus = "approved"
	StatusRejected AdmissionStatus = "rejected"
)

func (s AdmissionStatus) CanTransitionTo(next AdmissionStatus) bool {
	switch s {
	case StatusPending:
		return next == StatusApproved || next == StatusRejected
	default:
		return false
	}
}

type CompatibilityAssessment struct {
	Protocol          string   `json:"protocol"`
	AuthType          string   `json:"auth_type"`
	APIEndpoints      []string `json:"api_endpoints"`
	AdapterComplexity string   `json:"adapter_complexity"`
}

type SecurityAssessment struct {
	DataExposureRisk string `json:"data_exposure_risk"`
	AuthRequirements string `json:"auth_requirements"`
	NetworkAccess    string `json:"network_access"`
}

type QualityAssessment struct {
	GitHubStars       int    `json:"github_stars"`
	LastUpdated       string `json:"last_updated"`
	TestCoverage      string `json:"test_coverage"`
	CommunityActivity string `json:"community_activity"`
}

type AdmissionReport struct {
	ID              string                   `json:"id"`
	AgentName       string                   `json:"agent_name"`
	Source          string                   `json:"source"`
	Compatibility   CompatibilityAssessment  `json:"compatibility"`
	Security        SecurityAssessment       `json:"security"`
	Quality         QualityAssessment        `json:"quality"`
	Recommendation  string                   `json:"recommendation"`
	AdapterDraft    *string                  `json:"adapter_draft,omitempty"`
	ReviewedBy      *string                  `json:"reviewed_by,omitempty"`
	Status          AdmissionStatus          `json:"status"`
	CreatedAt       time.Time                `json:"created_at"`
}
