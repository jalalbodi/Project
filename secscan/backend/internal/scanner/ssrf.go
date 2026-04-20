package scanner

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var blockedHostLabels = map[string]struct{}{
	"localhost": {},
}

func ResolveAndValidateTarget(ctx context.Context, raw string) (*ResolvedTarget, error) {
	target := strings.TrimSpace(raw)
	if target == "" {
		return nil, errors.New("url is required")
	}

	if !strings.Contains(target, "://") {
		target = "https://" + target
	}

	parsed, err := url.Parse(target)
	if err != nil {
		return nil, fmt.Errorf("invalid url: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("only http and https targets are allowed")
	}

	hostname := parsed.Hostname()
	if hostname == "" {
		return nil, errors.New("hostname is required")
	}

	if _, blocked := blockedHostLabels[strings.ToLower(hostname)]; blocked {
		return nil, fmt.Errorf("unsafe target hostname blocked: %s", hostname)
	}

	if strings.HasSuffix(strings.ToLower(hostname), ".local") || strings.HasSuffix(strings.ToLower(hostname), ".internal") {
		return nil, fmt.Errorf("unsafe internal hostname blocked: %s", hostname)
	}

	ips, err := net.DefaultResolver.LookupIPAddr(ctx, hostname)
	if err != nil {
		return nil, fmt.Errorf("dns resolution failed: %w", err)
	}
	if len(ips) == 0 {
		return nil, errors.New("target did not resolve to any IP")
	}

	stringified := make([]string, 0, len(ips))
	for _, addr := range ips {
		if isUnsafeIP(addr.IP) {
			return nil, fmt.Errorf("unsafe target blocked by ssrf protection: %s", addr.IP.String())
		}
		stringified = append(stringified, addr.IP.String())
	}

	port := parsed.Port()
	if port == "" {
		if parsed.Scheme == "https" {
			port = "443"
		} else {
			port = "80"
		}
	}

	normalized := *parsed
	normalized.Fragment = ""

	return &ResolvedTarget{
		Raw:        raw,
		URL:        &normalized,
		Hostname:   hostname,
		Port:       port,
		Scheme:     normalized.Scheme,
		IPs:        stringified,
		BaseURL:    fmt.Sprintf("%s://%s", normalized.Scheme, normalized.Host),
		DisplayURL: normalized.String(),
	}, nil
}

func isUnsafeIP(ip net.IP) bool {
	if ip == nil {
		return true
	}

	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalMulticast() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
		return true
	}

	privateBlocks := []string{
		"127.0.0.0/8",
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
		"169.254.0.0/16",
		"::1/128",
		"fc00::/7",
		"fe80::/10",
	}

	for _, cidr := range privateBlocks {
		_, network, err := net.ParseCIDR(cidr)
		if err == nil && network.Contains(ip) {
			return true
		}
	}

	return false
}

func NewSafeHTTPClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{
		Timeout:   timeout,
		KeepAlive: 30 * time.Second,
	}

	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			host, port, err := net.SplitHostPort(address)
			if err != nil {
				host = address
				port = "80"
			}

			ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
			if err != nil {
				return nil, err
			}

			for _, addr := range ips {
				if isUnsafeIP(addr.IP) {
					return nil, fmt.Errorf("blocked outbound connection to internal ip: %s", addr.IP.String())
				}
			}

			return dialer.DialContext(ctx, network, net.JoinHostPort(host, port))
		},
		TLSClientConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
		ForceAttemptHTTP2:   true,
		MaxIdleConns:        50,
		IdleConnTimeout:     30 * time.Second,
		TLSHandshakeTimeout: 10 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
	}

	client := &http.Client{
		Timeout: timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return http.ErrUseLastResponse
			}

			if _, err := ResolveAndValidateTarget(req.Context(), req.URL.String()); err != nil {
				return err
			}

			return nil
		},
	}

	return client
}
