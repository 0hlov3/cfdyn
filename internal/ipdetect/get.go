package ipdetect

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"time"

	"github.com/0hlov3/cfdyn/internal/models"
)

func GetPublicIP(ctx context.Context, cfg models.IPConfig) (netip.Addr, error) {
	url := cfg.Endpoint()
	if url == "" {
		return netip.Addr{}, errors.New("no endpoint: set EndpointOverride when Source=custom")
	}

	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = 6 * time.Second
	}
	httpClient := &http.Client{Timeout: timeout}

	// Optionally force v6 by swapping known endpoints if user strongly prefers v6.
	if cfg.PreferIPv6 {
		switch cfg.Source {
		case models.SourceCloudflare:
			// Force IPv6 literal for Cloudflare resolver (works on v6-capable hosts).
			url = "https://[2606:4700:4700::1111]/cdn-cgi/trace"
		case models.SourceIPify:
			// api64 already prefers v6 when available; leave as-is.
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("build request: %w", err)
	}
	req.Header.Set("User-Agent", "Dynaflare/1.0 (+https://github.com/you/yourrepo)")

	resp, err := httpClient.Do(req)
	if err != nil {
		return netip.Addr{}, fmt.Errorf("fetch %s: %w", url, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		io.Copy(io.Discard, resp.Body)
		return netip.Addr{}, fmt.Errorf("non-2xx from %s: %s", url, resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10)) // 64 KiB safety cap
	if err != nil {
		return netip.Addr{}, fmt.Errorf("read response: %w", err)
	}
	return parseIPBody(body)
}
