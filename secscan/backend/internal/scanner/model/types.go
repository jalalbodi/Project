package model

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

type Status string

const (
	StatusQueued    Status = "queued"
	StatusRunning   Status = "running"
	StatusCompleted Status = "completed"
	StatusFailed    Status = "failed"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

type Vulnerability struct {
	ID             string   `json:"id"`
	Module         string   `json:"module"`
	Title          string   `json:"title"`
	Severity       Severity `json:"severity"`
	OWASP          string   `json:"owasp"`
	Description    string   `json:"description"`
	Evidence       string   `json:"evidence"`
	Recommendation string   `json:"recommendation"`
	References     []string `json:"references,omitempty"`
}

type ModuleResult struct {
	Name        string         `json:"name"`
	Status      Status         `json:"status"`
	Score       int            `json:"score"`
	StartedAt   time.Time      `json:"started_at"`
	CompletedAt time.Time      `json:"completed_at"`
	DurationMS  int64          `json:"duration_ms"`
	Error       string         `json:"error,omitempty"`
	Meta        map[string]any `json:"meta,omitempty"`
	Findings    []Vulnerability `json:"findings"`
}

type Summary struct {
	ModulesTotal     int `json:"modules_total"`
	ModulesCompleted int `json:"modules_completed"`
	PassedChecks     int `json:"passed_checks"`
	WarningCount     int `json:"warning_count"`
	FailCount        int `json:"fail_count"`
}

type ScanReport struct {
	ID               string                   `json:"id"`
	Target           string                   `json:"target"`
	NormalizedTarget string                   `json:"normalized_target"`
	Status           Status                   `json:"status"`
	Score            int                      `json:"score"`
	Grade            string                   `json:"grade"`
	Progress         int                      `json:"progress"`
	CreatedAt        time.Time                `json:"created_at"`
	UpdatedAt        time.Time                `json:"updated_at"`
	Summary          Summary                  `json:"summary"`
	Modules          map[string]*ModuleResult `json:"modules"`
	Vulnerabilities  []Vulnerability          `json:"vulnerabilities"`
}

type ScanUpdate struct {
	Type      string      `json:"type"`
	ScanID    string      `json:"scan_id"`
	Status    Status      `json:"status"`
	Module    string      `json:"module,omitempty"`
	Message   string      `json:"message"`
	Progress  int         `json:"progress"`
	Timestamp time.Time   `json:"timestamp"`
	Report    *ScanReport `json:"report,omitempty"`
}

type ResolvedTarget struct {
	Raw        string
	URL        *url.URL
	Hostname   string
	Port       string
	Scheme     string
	IPs        []string
	BaseURL    string
	DisplayURL string
}

type Module interface {
	Name() string
	Run(ctx context.Context, target *ResolvedTarget, client *http.Client) ModuleResult
}
