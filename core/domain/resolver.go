package domain

// DNSConfig is the managed file the native DNS worker reads. Records map a
// hostname, or a "*.suffix" wildcard, to an IP address.
type DNSConfig struct {
	Port        uint16            `json:"port"`
	Records     map[string]string `json:"records"`
	Upstreams   []string          `json:"upstreams"`
	RecordsFile string            `json:"records_file"`
	SystemHosts bool              `json:"system_hosts"`
}
