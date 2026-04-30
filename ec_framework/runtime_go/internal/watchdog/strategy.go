package watchdog

import "time"

type AutoApprovePolicy struct {
	Drain      bool `json:"drain"`
	Isolate    bool `json:"isolate"`
	Replace    bool `json:"replace"`
	ForceLeave bool `json:"force_leave"`
}

type EmergencyActions struct {
	Enabled                 bool   `json:"enabled"`
	NodeUnresponsive        string `json:"node_unresponsive"`
	CascadeFailureThreshold int    `json:"cascade_failure_threshold"`
}

type Strategy struct {
	HealthCheckInterval  string            `json:"health_check_interval"`
	HeartbeatTimeout     string            `json:"heartbeat_timeout"`
	CatalogStaleTimeout  string            `json:"catalog_stale_timeout"`
	AutoApprove          AutoApprovePolicy `json:"auto_approve"`
	EmergencyActions     EmergencyActions  `json:"emergency_actions"`
	ReroutePolicy        string            `json:"reroute_policy"`
}

func DefaultStrategy() *Strategy {
	return &Strategy{
		HealthCheckInterval: "30s",
		HeartbeatTimeout:    "90s",
		CatalogStaleTimeout: "2h",
		AutoApprove: AutoApprovePolicy{
			Drain:      true,
			Isolate:    true,
			Replace:    false,
			ForceLeave: false,
		},
		EmergencyActions: EmergencyActions{
			Enabled:                 false,
			NodeUnresponsive:       "isolate",
			CascadeFailureThreshold: 3,
		},
		ReroutePolicy: "capability_fallback",
	}
}

func (s *Strategy) ShouldAutoApprove(action string) bool {
	switch action {
	case "drain":
		return s.AutoApprove.Drain
	case "isolate":
		return s.AutoApprove.Isolate
	case "replace":
		return s.AutoApprove.Replace
	case "force_leave":
		return s.AutoApprove.ForceLeave
	default:
		return false
	}
}

func (s *Strategy) HealthCheckDuration() time.Duration {
	d, err := time.ParseDuration(s.HealthCheckInterval)
	if err != nil {
		return 30 * time.Second
	}
	return d
}

func (s *Strategy) HeartbeatTimeoutDuration() time.Duration {
	d, err := time.ParseDuration(s.HeartbeatTimeout)
	if err != nil {
		return 90 * time.Second
	}
	return d
}

func (s *Strategy) CatalogStaleDuration() time.Duration {
	d, err := time.ParseDuration(s.CatalogStaleTimeout)
	if err != nil {
		return 2 * time.Hour
	}
	return d
}
