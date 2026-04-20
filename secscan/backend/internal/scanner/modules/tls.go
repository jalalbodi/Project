package modules

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"time"

	"secscan/backend/internal/scanner/model"
)

type TLSScanner struct{}

func NewTLSScanner() *TLSScanner {
	return &TLSScanner{}
}

func (t *TLSScanner) Name() string {
	return "tls"
}

func (t *TLSScanner) Run(ctx context.Context, target *model.ResolvedTarget, _ *http.Client) model.ModuleResult {
	if target.Scheme != "https" {
		return model.ModuleResult{
			Status: model.StatusCompleted,
			Score:  40,
			Findings: []model.Vulnerability{
				{
					ID:             "TLS-NO-HTTPS",
					Module:         t.Name(),
					Title:          "Target does not use HTTPS",
					Severity:       model.SeverityHigh,
					OWASP:          "A02:2021 Cryptographic Failures",
					Description:    "Traffic can be intercepted or modified in transit when HTTPS is not enforced.",
					Evidence:       fmt.Sprintf("Scanned scheme: %s", target.Scheme),
					Recommendation: "Enable HTTPS and redirect all HTTP traffic to TLS-protected endpoints.",
				},
			},
			Meta: map[string]any{
				"supported_versions": []string{},
			},
		}
	}

	supported := make([]string, 0)
	findings := make([]model.Vulnerability, 0)
	score := 100

	versionCandidates := []struct {
		name    string
		version uint16
	}{
		{name: "TLS1.0", version: tls.VersionTLS10},
		{name: "TLS1.1", version: tls.VersionTLS11},
		{name: "TLS1.2", version: tls.VersionTLS12},
		{name: "TLS1.3", version: tls.VersionTLS13},
	}

	for _, candidate := range versionCandidates {
		dialer := &net.Dialer{Timeout: 5 * time.Second}
		conn, err := tls.DialWithDialer(dialer, "tcp", net.JoinHostPort(target.IPs[0], target.Port), &tls.Config{
			ServerName:         target.Hostname,
			InsecureSkipVerify: true,
			MinVersion:         candidate.version,
			MaxVersion:         candidate.version,
		})
		if err == nil {
			supported = append(supported, candidate.name)
			_ = conn.Close()
		}
	}

	for _, version := range supported {
		if version == "TLS1.0" || version == "TLS1.1" {
			score -= 20
			findings = append(findings, model.Vulnerability{
				ID:             "TLS-LEGACY",
				Module:         t.Name(),
				Title:          fmt.Sprintf("Legacy TLS version supported: %s", version),
				Severity:       model.SeverityHigh,
				OWASP:          "A02:2021 Cryptographic Failures",
				Description:    "Legacy TLS versions weaken transport protection and may enable downgrade or known protocol attacks.",
				Evidence:       fmt.Sprintf("Handshake succeeded with %s", version),
				Recommendation: "Disable TLS 1.0 and TLS 1.1 and allow only TLS 1.2+.",
			})
		}
	}

	dialer := &net.Dialer{Timeout: 5 * time.Second}
	conn, err := tls.DialWithDialer(dialer, "tcp", net.JoinHostPort(target.IPs[0], target.Port), &tls.Config{
		ServerName:         target.Hostname,
		InsecureSkipVerify: true,
		MinVersion:         tls.VersionTLS12,
	})
	if err != nil {
		return model.ModuleResult{
			Status: model.StatusFailed,
			Score:  0,
			Error:  err.Error(),
			Meta: map[string]any{
				"supported_versions": supported,
			},
		}
	}
	defer conn.Close()

	state := conn.ConnectionState()
	if len(state.PeerCertificates) > 0 {
		cert := state.PeerCertificates[0]
		roots, _ := x509.SystemCertPool()
		if roots == nil {
			roots = x509.NewCertPool()
		}
		intermediates := x509.NewCertPool()
		for _, intermediate := range state.PeerCertificates[1:] {
			intermediates.AddCert(intermediate)
		}

		verifyOptions := x509.VerifyOptions{
			DNSName:       target.Hostname,
			Roots:         roots,
			Intermediates: intermediates,
		}

		if _, err := cert.Verify(verifyOptions); err != nil {
			score -= 25
			findings = append(findings, model.Vulnerability{
				ID:             "TLS-CERT-INVALID",
				Module:         t.Name(),
				Title:          "TLS certificate validation failed",
				Severity:       model.SeverityHigh,
				OWASP:          "A02:2021 Cryptographic Failures",
				Description:    "The certificate chain or hostname validation failed against the system trust store.",
				Evidence:       err.Error(),
				Recommendation: "Deploy a valid certificate chain that matches the hostname and is trusted by clients.",
			})
		}

		daysToExpiry := int(time.Until(cert.NotAfter).Hours() / 24)
		if daysToExpiry < 30 {
			score -= 10
			findings = append(findings, model.Vulnerability{
				ID:             "TLS-CERT-EXPIRING",
				Module:         t.Name(),
				Title:          "TLS certificate expires soon",
				Severity:       model.SeverityMedium,
				OWASP:          "A02:2021 Cryptographic Failures",
				Description:    "The server certificate is close to expiration and may cause service disruption if not rotated.",
				Evidence:       fmt.Sprintf("Certificate expires on %s (%d days remaining)", cert.NotAfter.Format(time.RFC3339), daysToExpiry),
				Recommendation: "Rotate the certificate before expiry and automate certificate renewal where possible.",
			})
		}
	}

	return model.ModuleResult{
		Status:   model.StatusCompleted,
		Score:    score,
		Findings: findings,
		Meta: map[string]any{
			"supported_versions":  supported,
			"cipher_suite":        tls.CipherSuiteName(state.CipherSuite),
			"negotiated_protocol": state.NegotiatedProtocol,
		},
	}
}
