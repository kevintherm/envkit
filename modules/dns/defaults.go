package dns

// WorkerCommand is the hidden CLI subcommand that runs the resolver.
const WorkerCommand = "dns-worker"

// Port 53 needs root (ADR 0004), so the resolver listens on loopback 10053.
const defaultPort = 10053

// FlyEnv's English defaults, minus the duplicates.
var upstreams = []string{"1.1.1.1:53", "8.8.8.8:53"}

const siteAddress = "127.0.0.1"
