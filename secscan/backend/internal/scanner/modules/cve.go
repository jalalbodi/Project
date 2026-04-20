package modules

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"secscan/backend/internal/scanner/model"
)

type CVEScanner struct {
	logger *slog.Logger
}

type detectedTechnology struct {
	Product string
	Version string
	Source  string
}

type nvdResponse struct {
	Vulnerabilities []struct {
		CVE struct {
			ID           string `json:"id"`
			Descriptions []struct {
				Value string `json:"value"`
			} `json:"descriptions"`
			Metrics struct {
				CVSSMetricV31 []struct {
					CVSSData struct {
						BaseScore float64 `json:"baseScore"`
					} `json:"cvssData"`
				} `json:"cvssMetricV31"`
			} `json:"metrics"`
			References []struct {
				URL string `json:"url"`
			} `json:"references"`
		} `json:"cve"`
	} `json:"vulnerabilities"`
}

type cveItem struct {
	ID          string
	Description string
	Severity    model.Severity
	References  []string
}

func NewCVEScanner(logger *slog.Logger) *CVEScanner {
	return &CVEScanner{logger: logger}
}

func (c *CVEScanner) Name() string {
	return "cve"
}

func (c *CVEScanner) Run(ctx context.Context, target *model.ResolvedTarget, client *http.Client) model.ModuleResult {
	req, err := newRequest(ctx, http.MethodGet, target.DisplayURL)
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

	techs := detectTechnologies(resp, body)
	findings := make([]model.Vulnerability, 0)
	score := 100

	for _, tech := range techs {
		cves, lookupErr := c.lookupCVEs(ctx, tech)
		if lookupErr != nil {
			c.logger.Warn("cve lookup failed", "product", tech.Product, "version", tech.Version, "error", lookupErr)
			cves = fallbackCVEs(tech)
		}

		for _, cve := range cves {
			score -= severityPenalty(cve.Severity)
			findings = append(findings, model.Vulnerability{
				ID:             cve.ID,
				Module:         c.Name(),
				Title:          fmt.Sprintf("Known CVE associated with %s %s", tech.Product, tech.Version),
				Severity:       cve.Severity,
				OWASP:          "A06:2021 Vulnerable and Outdated Components",
				Description:    cve.Description,
				Evidence:       fmt.Sprintf("Fingerprint source=%s product=%s version=%s", tech.Source, tech.Product, tech.Version),
				Recommendation: fmt.Sprintf("Upgrade %s to a non-vulnerable supported release and verify fix with dependency or infrastructure inventory.", tech.Product),
				References:     cve.References,
			})
		}
	}

	if score < 0 {
		score = 0
	}

	metaTechs := make([]string, 0, len(techs))
	for _, tech := range techs {
		if tech.Version != "" {
			metaTechs = append(metaTechs, fmt.Sprintf("%s %s", tech.Product, tech.Version))
		} else {
			metaTechs = append(metaTechs, tech.Product)
		}
	}

	return model.ModuleResult{
		Status:   model.StatusCompleted,
		Score:    score,
		Findings: findings,
		Meta: map[string]any{
			"detected_technologies": metaTechs,
		},
	}
}

func detectTechnologies(resp *http.Response, body string) []detectedTechnology {
	found := make([]detectedTechnology, 0)

	serverHeader := resp.Header.Get("Server")
	if match := regexp.MustCompile(`(?i)(apache|nginx)/([0-9.]+)`).FindStringSubmatch(serverHeader); len(match) == 3 {
		found = append(found, detectedTechnology{
			Product: strings.ToUpper(match[1][:1]) + strings.ToLower(match[1][1:]),
			Version: match[2],
			Source:  "Server header",
		})
	}

	xPoweredBy := resp.Header.Get("X-Powered-By")
	if match := regexp.MustCompile(`(?i)(php|asp\.net|express|next\.js)[ /]?([0-9.]+)?`).FindStringSubmatch(xPoweredBy); len(match) >= 2 {
		found = append(found, detectedTechnology{
			Product: strings.TrimSpace(match[1]),
			Version: strings.TrimSpace(match[2]),
			Source:  "X-Powered-By header",
		})
	}

	metaMatch := regexp.MustCompile(`(?i)<meta[^>]+name=["']generator["'][^>]+content=["']([^"']+)["']`).FindStringSubmatch(body)
	if len(metaMatch) == 2 {
		parts := strings.Fields(metaMatch[1])
		if len(parts) > 0 {
			version := ""
			if len(parts) > 1 {
				version = parts[1]
			}
			found = append(found, detectedTechnology{
				Product: parts[0],
				Version: version,
				Source:  "meta generator",
			})
		}
	}

	return dedupeTechs(found)
}

func dedupeTechs(input []detectedTechnology) []detectedTechnology {
	seen := make(map[string]struct{})
	out := make([]detectedTechnology, 0, len(input))
	for _, item := range input {
		key := strings.ToLower(item.Product + ":" + item.Version)
		if _, ok := seen[key]; ok || item.Product == "" {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, item)
	}
	return out
}

func (c *CVEScanner) lookupCVEs(ctx context.Context, tech detectedTechnology) ([]cveItem, error) {
	if tech.Version == "" {
		return nil, nil
	}

	requestCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()

	endpoint := fmt.Sprintf("https://services.nvd.nist.gov/rest/json/cves/2.0?keywordSearch=%s&resultsPerPage=3", url.QueryEscape(strings.TrimSpace(tech.Product+" "+tech.Version)))
	req, err := http.NewRequestWithContext(requestCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "SecScan/1.0 (+local security scanner)")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("nvd lookup returned %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 512*1024))
	if err != nil {
		return nil, err
	}

	var payload nvdResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	items := make([]cveItem, 0)
	for _, vuln := range payload.Vulnerabilities {
		severity := model.SeverityMedium
		if len(vuln.CVE.Metrics.CVSSMetricV31) > 0 {
			baseScore := vuln.CVE.Metrics.CVSSMetricV31[0].CVSSData.BaseScore
			switch {
			case baseScore >= 9:
				severity = model.SeverityCritical
			case baseScore >= 7:
				severity = model.SeverityHigh
			case baseScore >= 4:
				severity = model.SeverityMedium
			default:
				severity = model.SeverityLow
			}
		}

		description := ""
		if len(vuln.CVE.Descriptions) > 0 {
			description = vuln.CVE.Descriptions[0].Value
		}

		refs := make([]string, 0, len(vuln.CVE.References))
		for _, ref := range vuln.CVE.References {
			refs = append(refs, ref.URL)
		}

		items = append(items, cveItem{
			ID:          vuln.CVE.ID,
			Description: description,
			Severity:    severity,
			References:  refs,
		})
	}

	return items, nil
}

func fallbackCVEs(tech detectedTechnology) []cveItem {
	key := strings.ToLower(tech.Product + ":" + tech.Version)
	switch key {
	case "apache:2.4.49":
		return []cveItem{
			{
				ID:          "CVE-2021-41773",
				Description: "Apache HTTP Server 2.4.49 is vulnerable to path traversal and file disclosure under specific alias configurations.",
				Severity:    model.SeverityCritical,
				References:  []string{"https://nvd.nist.gov/vuln/detail/CVE-2021-41773"},
			},
			{
				ID:          "CVE-2021-42013",
				Description: "A follow-up Apache HTTP Server issue allowed RCE in some path traversal exploitation scenarios.",
				Severity:    model.SeverityCritical,
				References:  []string{"https://nvd.nist.gov/vuln/detail/CVE-2021-42013"},
			},
		}
	case "php:7.4":
		return []cveItem{
			{
				ID:          "PHP-7.4-EOL",
				Description: "PHP 7.4 is end-of-life and no longer receives routine security fixes.",
				Severity:    model.SeverityHigh,
				References:  []string{"https://www.php.net/supported-versions.php"},
			},
		}
	default:
		return nil
	}
}

func severityPenalty(severity model.Severity) int {
	switch severity {
	case model.SeverityCritical:
		return 25
	case model.SeverityHigh:
		return 18
	case model.SeverityMedium:
		return 10
	case model.SeverityLow:
		return 5
	default:
		return 2
	}
}
