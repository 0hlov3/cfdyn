package models

type Config struct {
	Cloudflare Cloudflare `json:"cloudflare" yaml:"cloudflare"`
}

type Cloudflare struct {
	Records []RecordConfig `json:"records"`
}

type RecordConfig struct {
	Name    string `json:"name"`
	Ttl     int    `json:"ttl"`
	Type    string `json:"type"`
	Comment string `json:"comment"`
	Content string `json:"content"`
	Proxied bool   `json:"proxied"`
}
