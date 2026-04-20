package modules

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"secscan/backend/internal/scanner/model"
)

type FuzzScanner struct{}

func NewFuzzScanner() *FuzzScanner {
	return &FuzzScanner{}
}

func (f *FuzzScanner) Name() string {
	return "fuzz"
}

func (f *FuzzScanner) Run(ctx context.Context, target *model.ResolvedTarget, client *http.Client) model.ModuleResult {
	wordlist := []string{
		"/admin",
		"/login",
		"/.env",
		"/.git/HEAD",
		"/backup.zip",
		"/server-status",
		"/phpinfo.php",
		"/actuator/health",
		"/actuator/env",
		"/debug",
		"/api/docs",
	}

	type discoveredPath struct {
		path   string
		status int
	}

	interestingStatuses := map[int]struct{}{
		200: {},
		204: {},
		301: {},
		302: {},
		401: {},
		403: {},
	}

	results := make(chan discoveredPath, len(wordlist))
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 6)

	for _, path := range wordlist {
		wg.Add(1)
		semaphore <- struct{}{}

		go func(path string) {
			defer wg.Done()
			defer func() { <-semaphore }()

			req, err := newRequest(ctx, http.MethodGet, target.BaseURL+path)
			if err != nil {
				return
			}
			resp, err := client.Do(req)
			if err != nil {
				return
			}
			defer resp.Body.Close()

			if _, ok := interestingStatuses[resp.StatusCode]; ok {
				results <- discoveredPath{path: path, status: resp.StatusCode}
			}
		}(path)
	}

	wg.Wait()
	close(results)

	discovered := make([]string, 0)
	findings := make([]model.Vulnerability, 0)
	score := 100

	sensitiveIndicators := map[string]model.Severity{
		"/.env":          model.SeverityCritical,
		"/.git/HEAD":     model.SeverityHigh,
		"/backup.zip":    model.SeverityHigh,
		"/phpinfo.php":   model.SeverityHigh,
		"/actuator/env":  model.SeverityHigh,
		"/server-status": model.SeverityMedium,
	}

	for hit := range results {
		discovered = append(discovered, fmt.Sprintf("%s (%d)", hit.path, hit.status))
		if severity, sensitive := sensitiveIndicators[hit.path]; sensitive {
			score -= 18
			findings = append(findings, model.Vulnerability{
				ID:             "FZ-" + strings.TrimPrefix(strings.ToUpper(strings.ReplaceAll(hit.path, "/", "-")), "-"),
				Module:         f.Name(),
				Title:          fmt.Sprintf("Sensitive path discoverable: %s", hit.path),
				Severity:       severity,
				OWASP:          "A05:2021 Security Misconfiguration",
				Description:    "A sensitive administrative, debugging, or secrets-related path is reachable from the scan origin.",
				Evidence:       fmt.Sprintf("HTTP %d received for %s", hit.status, hit.path),
				Recommendation: "Remove the resource from public exposure, disable debug endpoints, or restrict access behind authentication and network controls.",
			})
		}
	}

	return model.ModuleResult{
		Status:   model.StatusCompleted,
		Score:    score,
		Findings: findings,
		Meta: map[string]any{
			"discovered_paths": discovered,
		},
	}
}
