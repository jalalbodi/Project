package modules

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"sort"
	"sync"
	"time"

	"secscan/backend/internal/scanner/model"
)

type PortsScanner struct{}

func NewPortsScanner() *PortsScanner {
	return &PortsScanner{}
}

func (p *PortsScanner) Name() string {
	return "ports"
}

func (p *PortsScanner) Run(ctx context.Context, target *model.ResolvedTarget, _ *http.Client) model.ModuleResult {
	ports := []int{21, 22, 25, 53, 80, 110, 143, 443, 587, 8080, 8443, 3000, 3306, 5432, 6379, 9200, 27017}

	targetPort := 0
	_, _ = fmt.Sscanf(target.Port, "%d", &targetPort)
	if targetPort > 0 {
		ports = append(ports, targetPort)
	}

	unique := make(map[int]struct{})
	for _, port := range ports {
		unique[port] = struct{}{}
	}

	dialer := net.Dialer{Timeout: 1200 * time.Millisecond}
	results := make(chan int, len(unique))
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, 16)

	for port := range unique {
		wg.Add(1)
		semaphore <- struct{}{}

		go func(port int) {
			defer wg.Done()
			defer func() { <-semaphore }()

			for _, ip := range target.IPs {
				address := net.JoinHostPort(ip, fmt.Sprintf("%d", port))
				conn, err := dialer.DialContext(ctx, "tcp", address)
				if err == nil {
					_ = conn.Close()
					results <- port
					return
				}
			}
		}(port)
	}

	wg.Wait()
	close(results)

	openPorts := make([]int, 0)
	for port := range results {
		openPorts = append(openPorts, port)
	}
	sort.Ints(openPorts)

	findings := make([]model.Vulnerability, 0)
	score := 100

	sensitivePorts := map[int]model.Severity{
		21:    model.SeverityHigh,
		22:    model.SeverityMedium,
		25:    model.SeverityMedium,
		3306:  model.SeverityHigh,
		5432:  model.SeverityHigh,
		6379:  model.SeverityCritical,
		9200:  model.SeverityHigh,
		27017: model.SeverityHigh,
	}

	for _, port := range openPorts {
		if severity, risky := sensitivePorts[port]; risky {
			score -= 15
			findings = append(findings, model.Vulnerability{
				ID:             fmt.Sprintf("PORT-%d", port),
				Module:         p.Name(),
				Title:          fmt.Sprintf("Sensitive service exposed on TCP/%d", port),
				Severity:       severity,
				OWASP:          "A05:2021 Security Misconfiguration",
				Description:    "A commonly sensitive administrative or data service is reachable from the scan origin.",
				Evidence:       fmt.Sprintf("Open TCP port detected: %d", port),
				Recommendation: "Restrict exposure with firewall rules, bind services privately, or require authenticated access through a bastion or VPN.",
			})
		}
	}

	return model.ModuleResult{
		Status:   model.StatusCompleted,
		Score:    score,
		Findings: findings,
		Meta: map[string]any{
			"open_ports": openPorts,
		},
	}
}
