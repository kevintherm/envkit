package domain

// FlyEnvWorkspace is the subset of the desktop application's exported records
// needed to translate project profiles and startup groups.
type FlyEnvWorkspace struct {
	Projects []FlyEnvProject `json:"projects"`
	Groups   []FlyEnvGroup   `json:"groups"`
}

type FlyEnvProject struct {
	ID                     string   `json:"id"`
	Module                 string   `json:"typeFlag"`
	Path                   string   `json:"path"`
	Comment                string   `json:"comment"`
	Version                string   `json:"binVersion"`
	CommandType            string   `json:"commandType"`
	RunCommand             string   `json:"runCommand"`
	RunFile                string   `json:"runFile"`
	IsService              bool     `json:"isService"`
	IsSudo                 bool     `json:"isSudo"`
	ProjectPort            uint16   `json:"projectPort"`
	AdditionalProjectPorts []uint16 `json:"additionalProjectPorts"`
	EnvType                string   `json:"envVarType"`
	EnvFile                string   `json:"envFile"`
}

type FlyEnvGroup struct {
	Name              string            `json:"name"`
	ContinueOnFailure bool              `json:"continueOnFailure"`
	Items             []FlyEnvGroupItem `json:"items"`
}

type FlyEnvGroupItem struct {
	Type        string `json:"type"`
	Module      string `json:"module"`
	VersionPath string `json:"versionPath"`
	VersionBin  string `json:"versionBin"`
	ProjectID   string `json:"projectId"`
}
