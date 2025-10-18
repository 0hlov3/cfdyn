package ipdetect

import (
	"encoding/json"
	"fmt"
	"net/netip"
	"strings"
)

func parseIPBody(body []byte) (netip.Addr, error) {
	s := strings.TrimSpace(string(body))

	// 1) Cloudflare trace format: lines with "ip=..."
	if strings.Contains(s, "\n") && strings.Contains(s, "ip=") {
		for _, line := range strings.Split(s, "\n") {
			if strings.HasPrefix(line, "ip=") {
				return parseAddr(strings.TrimPrefix(line, "ip="))
			}
		}
	}

	// 2) JSON: {"ip":"1.2.3.4"}
	var j struct {
		IP string `json:"ip"`
	}
	if json.Unmarshal(body, &j) == nil && j.IP != "" {
		return parseAddr(j.IP)
	}

	// 3) Raw IP, possibly with trailing newline
	return parseAddr(s)
}

func parseAddr(s string) (netip.Addr, error) {
	ip, err := netip.ParseAddr(strings.TrimSpace(s))
	if err != nil {
		return netip.Addr{}, fmt.Errorf("invalid IP in response: %q: %w", s, err)
	}
	return ip, nil
}
