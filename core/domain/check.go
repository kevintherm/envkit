package domain

type Check struct {
	Name   string `json:"check"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

type SiteCheck struct {
	Name         string
	HostsAddress string
	DialAddress  string
	Port         uint16
	TLS          bool
	Upstreams    []uint16
}
