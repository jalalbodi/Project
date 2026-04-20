package modules

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"secscan/backend/internal/scanner/model"
)

type XSSScanner struct{}

func NewXSSScanner() *XSSScanner {
	return &XSSScanner{}
}

func (x *XSSScanner) Name() string {
	return "xss"
}

func (x *XSSScanner) Run(ctx context.Context, target *model.ResolvedTarget, client *http.Client) model.ModuleResult {
	payload := `"><svg/onload=alert('secscan')>`
	testURL := target.DisplayURL
	paramName := "q"

	if len(target.URL.Query()) > 0 {
		for key := range target.URL.Query() {
			paramName = key
			break
		}
	}

	testURL = withQuery(testURL, paramName, payload)
	req, err := newRequest(ctx, http.MethodGet, testURL)
	if err != nil {
		return model.ModuleResult{Status: model.StatusFailed, Score: 0, Error: err.Error()}
	}

	resp, err := client.Do(req)
	if err != nil {
		return model.ModuleResult{Status: model.StatusFailed, Score: 0, Error: err.Error()}
	}

	body, err := readBody(resp)
	if err != nil {
		return model.ModuleResult{Status: model.StatusFailed, Score: 0, Error: err.Error()}
	}

	findings := make([]model.Vulnerability, 0)
	score := 100

	if hasHTMLContent(resp) && strings.Contains(body, payload) {
		severity := model.SeverityHigh
		if resp.Header.Get("Content-Security-Policy") != "" {
			severity = model.SeverityMedium
		}

		score = 45
		findings = append(findings, model.Vulnerability{
			ID:             "XSS-REFLECTED",
			Module:         x.Name(),
			Title:          "Reflected payload observed in HTML response",
			Severity:       severity,
			OWASP:          "A03:2021 Injection",
			Description:    "A test XSS payload was reflected verbatim in an HTML response, indicating a likely reflected XSS sink.",
			Evidence:       fmt.Sprintf("Payload reflected via query parameter %q on %s", paramName, testURL),
			Recommendation: "Apply output encoding, context-aware templating, and a restrictive Content-Security-Policy.",
		})
	}

	return model.ModuleResult{
		Status:   model.StatusCompleted,
		Score:    score,
		Findings: findings,
		Meta: map[string]any{
			"tested_url": testURL,
			"payload":    payload,
		},
	}
}
