package modules

import (
	"context"
	"fmt"
	"net/http"
	"regexp"

	"secscan/backend/internal/scanner/model"
)

var sqlErrorPattern = regexp.MustCompile(`(?i)(sql syntax|mysql|postgresql|sqlite|psql:|odbc|ora-\d+|syntax error at or near)`)

type SQLiScanner struct{}

func NewSQLiScanner() *SQLiScanner {
	return &SQLiScanner{}
}

func (s *SQLiScanner) Name() string {
	return "sqli"
}

func (s *SQLiScanner) Run(ctx context.Context, target *model.ResolvedTarget, client *http.Client) model.ModuleResult {
	paramName := "id"
	if len(target.URL.Query()) > 0 {
		for key := range target.URL.Query() {
			paramName = key
			break
		}
	}

	baselineURL := withQuery(target.DisplayURL, paramName, "1")
	injectedURL := withQuery(target.DisplayURL, paramName, `' OR 1=1 --`)

	baselineReq, err := newRequest(ctx, http.MethodGet, baselineURL)
	if err != nil {
		return model.ModuleResult{Status: model.StatusFailed, Score: 0, Error: err.Error()}
	}
	baselineResp, err := client.Do(baselineReq)
	if err != nil {
		return model.ModuleResult{Status: model.StatusFailed, Score: 0, Error: err.Error()}
	}
	baselineBody, err := readBody(baselineResp)
	if err != nil {
		return model.ModuleResult{Status: model.StatusFailed, Score: 0, Error: err.Error()}
	}

	injectedReq, err := newRequest(ctx, http.MethodGet, injectedURL)
	if err != nil {
		return model.ModuleResult{Status: model.StatusFailed, Score: 0, Error: err.Error()}
	}
	injectedResp, err := client.Do(injectedReq)
	if err != nil {
		return model.ModuleResult{Status: model.StatusFailed, Score: 0, Error: err.Error()}
	}
	injectedBody, err := readBody(injectedResp)
	if err != nil {
		return model.ModuleResult{Status: model.StatusFailed, Score: 0, Error: err.Error()}
	}

	score := 100
	findings := make([]model.Vulnerability, 0)

	if sqlErrorPattern.MatchString(injectedBody) {
		score = 35
		findings = append(findings, model.Vulnerability{
			ID:             "SQLI-ERROR-BASED",
			Module:         s.Name(),
			Title:          "SQL error pattern leaked to client",
			Severity:       model.SeverityHigh,
			OWASP:          "A03:2021 Injection",
			Description:    "A payload likely triggered a backend SQL error and the error signature was reflected in the response.",
			Evidence:       fmt.Sprintf("Injected URL %s returned SQL-like error text", injectedURL),
			Recommendation: "Use parameterized queries, suppress raw database errors, and validate input server-side.",
		})
	} else {
		diff := len(injectedBody) - len(baselineBody)
		if diff < 0 {
			diff = -diff
		}
		if baselineResp.StatusCode != injectedResp.StatusCode || diff > 400 {
			score = 55
			findings = append(findings, model.Vulnerability{
				ID:             "SQLI-BEHAVIORAL",
				Module:         s.Name(),
				Title:          "Response behavior changed significantly under SQLi payload",
				Severity:       model.SeverityMedium,
				OWASP:          "A03:2021 Injection",
				Description:    "A SQLi payload caused a material difference in response code or body size compared with a baseline request.",
				Evidence:       fmt.Sprintf("Baseline status/body=%d/%d, injected status/body=%d/%d", baselineResp.StatusCode, len(baselineBody), injectedResp.StatusCode, len(injectedBody)),
				Recommendation: "Review parameter handling for the tested endpoint and enforce prepared statements with strict input validation.",
			})
		}
	}

	return model.ModuleResult{
		Status:   model.StatusCompleted,
		Score:    score,
		Findings: findings,
		Meta: map[string]any{
			"baseline_url": baselineURL,
			"injected_url": injectedURL,
		},
	}
}
