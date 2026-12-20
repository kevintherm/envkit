package domain

// FlyEnvData is a database data directory in FlyEnv's state. Version is the
// key FlyEnv files it under: major.minor for MySQL, major for PostgreSQL.
type FlyEnvData struct {
	Module  string `json:"module"`
	Version string `json:"version"`
	Dir     string `json:"dir"`
}

// DataImport reports a finished copy of FlyEnv data into devkit state.
type DataImport struct {
	Module  string  `json:"module"`
	Version Version `json:"version"`
	From    string  `json:"from"`
	To      string  `json:"to"`
}
