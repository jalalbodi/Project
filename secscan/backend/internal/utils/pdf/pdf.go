package pdf

import (
	"bytes"
	"fmt"
	"sort"
	"strings"

	"github.com/phpdave11/gofpdf"

	"secscan/backend/internal/scanner"
)

func Generate(report scanner.ScanReport) ([]byte, error) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetTitle("SecScan Report", false)
	pdf.SetMargins(12, 12, 12)
	pdf.AddPage()

	pdf.SetFont("Arial", "B", 20)
	pdf.CellFormat(0, 10, "SecScan Security Report", "", 1, "L", false, 0, "")

	pdf.SetFont("Arial", "", 11)
	pdf.MultiCell(0, 6, fmt.Sprintf("Target: %s\nGrade: %s\nScore: %d\nStatus: %s\nGenerated: %s", report.NormalizedTarget, report.Grade, report.Score, report.Status, report.UpdatedAt.Format("2006-01-02 15:04:05 UTC")), "", "L", false)
	pdf.Ln(2)

	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(0, 8, "Module Scores", "", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 10)

	for _, moduleName := range orderedModules(report.Modules) {
		module := report.Modules[moduleName]
		line := fmt.Sprintf("%s | status=%s | score=%d | findings=%d", module.Name, module.Status, module.Score, len(module.Findings))
		pdf.MultiCell(0, 5, line, "", "L", false)
	}

	pdf.Ln(2)
	pdf.SetFont("Arial", "B", 14)
	pdf.CellFormat(0, 8, "Vulnerabilities", "", 1, "L", false, 0, "")
	pdf.SetFont("Arial", "", 10)

	if len(report.Vulnerabilities) == 0 {
		pdf.MultiCell(0, 5, "No vulnerabilities detected by the current heuristic modules.", "", "L", false)
	} else {
		for _, finding := range report.Vulnerabilities {
			text := fmt.Sprintf("[%s] %s\nModule: %s | OWASP: %s\nEvidence: %s\nRecommendation: %s",
				strings.ToUpper(string(finding.Severity)),
				finding.Title,
				finding.Module,
				finding.OWASP,
				finding.Evidence,
				finding.Recommendation,
			)
			pdf.MultiCell(0, 5, text, "1", "L", false)
			pdf.Ln(1)
		}
	}

	var buffer bytes.Buffer
	if err := pdf.Output(&buffer); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

func orderedModules(modules map[string]*scanner.ModuleResult) []string {
	names := make([]string, 0, len(modules))
	for name := range modules {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
