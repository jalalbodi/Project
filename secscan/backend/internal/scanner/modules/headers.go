package modules

import (
	"context"
	"fmt"
	"net/http"

	"secscan/backend/internal/scanner/model"
)

type HeadersScanner struct{}

func NewHeadersScanner() *HeadersScanner {
	return &HeadersScanner{}
}

func (h *HeadersScanner) Name() string {
	return "headers"
}

func (h *HeadersScanner) Run(ctx context.Context, target *model.ResolvedTarget, client *http.Client) model.ModuleResult {
	req, err := newRequest(ctx, http.MethodGet, target.DisplayURL)
	if err != nil {
		return model.ModuleResult{Status: model.StatusFailed, Score: 0, Error: err.Error()}
	}

	resp, err := client.Do(req)
	if err != nil {
		return model.ModuleResult{Status: model.StatusFailed, Score: 0, Error: err.Error()}
	}
	defer resp.Body.Close()

	expected := map[string]string{
		"Content-Security-Policy": "Define a restrictive CSP to reduce XSS impact.",
		"X-Frame-Options":         "Set DENY or SAMEORIGIN to prevent clickjacking.",
		"X-Content-Type-Options":  "Set nosniff to prevent MIME confusion.",
		"Referrer-Policy":         "Reduce referrer leakage with strict-origin-when-cross-origin or stricter.",
		"Permissions-Policy":      "Disable browser capabilities not required by the app.",
	}

	findings := make([]model.Vulnerability, 0)
	score := 100
	meta := map[string]any{
		"status_code": resp.StatusCode,
		"headers": map[string]string{
			"Content-Security-Policy":   resp.Header.Get("Content-Security-Policy"),
			"Strict-Transport-Security": resp.Header.Get("Strict-Transport-Security"),
			"X-Frame-Options":           resp.Header.Get("X-Frame-Options"),
			"X-Content-Type-Options":    resp.Header.Get("X-Content-Type-Options"),
			"Referrer-Policy":           resp.Header.Get("Referrer-Policy"),
			"Permissions-Policy":        resp.Header.Get("Permissions-Policy"),
			"Server":                    resp.Header.Get("Server"),
			"X-Powered-By":              resp.Header.Get("X-Powered-By"),
		},
	}

	for header, recommendation := range expected {
		if resp.Header.Get(header) == "" {
			score -= 12
			findings = append(findings, model.Vulnerability{
				ID:             fmt.Sprintf("HDR-%s", header),
				Module:         h.Name(),
				Title:          fmt.Sprintf("Missing %s header", header),
				Severity:       model.SeverityMedium,
				OWASP:          "A05:2021 Security Misconfiguration",
				Description:    "A recommended defensive response header is missing.",
				Evidence:       fmt.Sprintf("Header %s was absent from the response.", header),
				Recommendation: recommendation,
			})
		}
	}

	if target.Scheme == "https" && resp.Header.Get("Strict-Transport-Security") == "" {
		score -= 15
		findings = append(findings, model.Vulnerability{
			ID:             "HDR-HSTS",
			Module:         h.Name(),
			Title:          "Missing Strict-Transport-Security header",
			Severity:       model.SeverityHigh,
			OWASP:          "A05:2021 Security Misconfiguration",
			Description:    "The application uses HTTPS but does not instruct clients to enforce HTTPS for future requests.",
			Evidence:       "Strict-Transport-Security header was not present on an HTTPS response.",
			Recommendation: "Enable HSTS with a sufficiently long max-age and preload only after validating subdomain HTTPS readiness.",
		})
	}

	if poweredBy := resp.Header.Get("X-Powered-By"); poweredBy != "" {
		score -= 5
		findings = append(findings, model.Vulnerability{
			ID:             "HDR-XPOWEREDBY",
			Module:         h.Name(),
			Title:          "Technology disclosure via X-Powered-By header",
			Severity:       model.SeverityLow,
			OWASP:          "A05:2021 Security Misconfiguration",
			Description:    "Verbose framework disclosure can simplify reconnaissance and targeted exploit selection.",
			Evidence:       fmt.Sprintf("X-Powered-By: %s", poweredBy),
			Recommendation: "Strip technology disclosure headers at the application or reverse proxy layer.",
		})
	}

	return model.ModuleResult{
		Status:   model.StatusCompleted,
		Score:    score,
		Findings: findings,
		Meta:     meta,
	}
}
