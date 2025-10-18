package models

import (
	"fmt"
	"net/netip"
	"time"
)

type IPSource string

const (
	SourceCloudflare IPSource = "cloudflare" // https://cloudflare.com/cdn-cgi/trace
	SourceIPify      IPSource = "ipify"      // https://api64.ipify.org?format=json
	SourceCustom     IPSource = "custom"     // provide your own URL
)

type IPConfig struct {
	// Which source to use. Default: cloudflare
	Source IPSource `json:"ipSource" yaml:"ipSource"`

	// Optional: when Source=custom, use this URL. Also works as an override for other sources.
	// Example:
	//   - Cloudflare v6: https://[2606:4700:4700::1111]/cdn-cgi/trace
	//   - Plain text IP: https://ifconfig.co/ip
	//   - JSON: https://api64.ipify.org?format=json
	EndpointOverride   string `json:"ipEndpointOverride" yaml:"ipEndpointOverride"`
	EndpointOverrideV4 string `json:"ipEndpointOverrideV4" yaml:"ipEndpointOverrideV4"`
	EndpointOverrideV6 string `json:"ipEndpointOverrideV6" yaml:"ipEndpointOverrideV6"`

	// Network timeouts. Sensible defaults used if zero.
	Timeout time.Duration `json:"timeout" yaml:"timeout"`

	// Optional: prefer IPv6 if both available and endpoint supports dual-stack.
	PreferIPv6 bool `json:"preferIPv6" yaml:"preferIPv6"`
}

func (c *IPConfig) Endpoint() string {
	if c.EndpointOverride != "" {
		return c.EndpointOverride
	}
	switch c.Source {
	case SourceCloudflare:
		return "https://cloudflare.com/cdn-cgi/trace"
	case SourceIPify:
		return "https://api64.ipify.org?format=json"
	case SourceCustom:
		return ""
	default:
		return "https://cloudflare.com/cdn-cgi/trace"
	}
}

type IPs struct {
	V4    *netip.Addr
	V6    *netip.Addr
	ErrV4 error
	ErrV6 error
}

func (ips IPs) HasV4() bool { return ips.V4 != nil }
func (ips IPs) HasV6() bool { return ips.V6 != nil }

func (ips IPs) StatusLines() []string {
	lines := []string{}
	if ips.HasV4() {
		lines = append(lines, fmt.Sprintf("IPv4: %s", ips.V4.String()))
	} else {
		lines = append(lines, "IPv4: no IPv4 detected")
	}
	if ips.HasV6() {
		lines = append(lines, fmt.Sprintf("IPv6: %s", ips.V6.String()))
	} else {
		lines = append(lines, "IPv6: no IPv6 detected")
	}
	return lines
}
