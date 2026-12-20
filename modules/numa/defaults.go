package numa

// Numa's own defaults bind 53, 80, 443 and 853, which need root and collide
// with FlyEnv. devkit keeps every listener on unprivileged loopback ports.
const (
	defaultPort = 15353
	apiPort     = 15380
)

var upstreams = []string{"9.9.9.9", "1.1.1.1"}

const fallback = "8.8.8.8"

const siteAddress = "127.0.0.1"
