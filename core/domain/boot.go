package domain

type BootOptions struct {
	Domain    string
	EnvFile   string
	WaitPort  uint16
	Now       bool
	Linger    bool
	Firewalld bool
}
