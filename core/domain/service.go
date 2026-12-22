package domain

const ManagedHeader = "# managed by devkit\n"
const ManagedINIHeader = "; # managed by devkit\n"

type ServicePaths struct {
	Server string
	Run    string
	WWW    string
	Data   string
	Socket string
	PID    string
}

type ServiceInput struct {
	ID      InstanceID
	Install Install
	Paths   ServicePaths
	Port    uint16
	Sites   []SiteBinding
	TLSPort uint16
	Root    string
	Project []byte
	// Ports holds named listeners beyond main and tls, after config overrides.
	Ports map[string]uint16
	// Hosts lists every configured site hostname, for resolver modules.
	Hosts []string
	// Env carries provisioned secrets. It reaches the process environment only,
	// never generated files or argv, so it stays out of `ps` output.
	Env map[string]string
	// FTPAccounts lists the configured virtual FTP users, for FTP servers.
	FTPAccounts []FTPAccount
}

type ManagedFile struct {
	Path string
	Data []byte
}

type ServicePlan struct {
	Process    ProcessSpec
	Stop       Signal
	Port       PortSpec
	ExtraPorts []PortSpec
	Socket     string
	// ReadyPath, when set, makes readiness an HTTP GET on Port or Socket that must
	// return 200, for services that listen before they are usable.
	ReadyPath   string
	Dirs        []string
	Files       []ManagedFile
	NativeFiles []string
	Init        *Initialization
	// Commands run on every start, after Files are written, to compile them
	// into the formats the service reads (pure-pw mkdb).
	Commands []Command
	// ReloadCheck validates the candidate config before signalling the running process.
	ReloadCheck *Command
}

type Command struct {
	Bin  string
	Args []string
}

type ServiceResult struct {
	Target string     `json:"target"`
	ID     InstanceID `json:"instance,omitempty"`
	Outcome
}

type Initialization struct {
	Bin      string
	Args     []string
	Data     string
	Log      string
	Password string
}

type HTTPServeConfig struct {
	Root string `json:"root"`
	Port uint16 `json:"port"`
}
