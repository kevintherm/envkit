package usecase

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
	"unicode"

	"github.com/kevintherm/envkit/core/domain"
)

func flyEnvModule(value string) string {
	name := strings.ToLower(value)
	switch name {
	case "golang":
		return "go"
	case "nodejs":
		return "node"
	case "httpd":
		return "apache"
	case "mail-pit":
		return "mailpit"
	case "ftp-srv", "ftpsrv":
		return "ftp-srv"
	}
	return name
}

func flyEnvName(value string) string {
	return strings.Trim(regexp.MustCompile(`[^a-z0-9.]+`).ReplaceAllString(strings.ToLower(value), "-"), "-.")
}

func (s Services) translateProject(old domain.FlyEnvProject) (domain.Project, error) {
	name := old.Comment
	if strings.TrimSpace(name) == "" {
		name = filepath.Base(old.Path)
	}
	p := domain.Project{Name: flyEnvName(flyEnvModule(old.Module) + "-" + name), Directory: old.Path}
	if old.IsSudo || old.EnvType == "specify" {
		return p, fmt.Errorf("privileged commands and inline environment values require manual review")
	}
	if old.EnvType == "file" {
		p.EnvFile = old.EnvFile
	}
	if old.Version != "" {
		version, err := domain.ParseVersion(old.Version)
		if err != nil {
			return p, err
		}
		p.Runtimes = map[string]domain.Version{flyEnvModule(old.Module): version}
	}
	if old.IsService && old.ProjectPort != 0 {
		p.Ports = append([]uint16{old.ProjectPort}, old.AdditionalProjectPorts...)
	}
	if old.CommandType == "file" {
		p.Command = []string{old.RunFile}
		if old.RunFile != "" && !filepath.IsAbs(old.RunFile) {
			p.Command[0] = "./" + old.RunFile
		}
	} else if old.RunCommand != "" {
		var err error
		if p.Command, err = commandWords(old.RunCommand); err != nil {
			return p, err
		}
	} else if module, err := s.Registry.Lookup(flyEnvModule(old.Module)); !old.IsService && err == nil && module.Runtime != "" {
		p.Command = []string{module.Runtime}
	}
	return p, s.validateProject(p)
}

func groupVersion(item domain.FlyEnvGroupItem) domain.Version {
	for _, path := range []string{item.VersionPath, item.VersionBin} {
		parts := strings.FieldsFunc(path, func(r rune) bool { return r == '/' || r == '\\' })
		for i := len(parts) - 1; i >= 0; i-- {
			candidate := regexp.MustCompile(`(?:^|[^0-9.])(v?[0-9]+\.[0-9]+(?:\.[0-9]+)*(?:_[0-9]+)?)$`).FindStringSubmatch(parts[i])
			if len(candidate) > 0 {
				v, _ := domain.ParseVersion(candidate[1])
				return v
			}
		}
	}
	return ""
}

// commandWords supports quoted literal arguments. Shell expansions, operators,
// and environment prefixes require the user to register a command explicitly.
func commandWords(command string) ([]string, error) {
	var words []string
	var word strings.Builder
	var quote rune
	var escaped, active bool
	for _, ch := range command {
		switch {
		case ch == '\n' || ch == '\r':
			return nil, fmt.Errorf("multiple commands require manual review")
		case escaped:
			if quote == '"' && !strings.ContainsRune("$`\"\\", ch) {
				word.WriteRune('\\')
			}
			word.WriteRune(ch)
			escaped = false
		case ch == quote && quote != 0:
			quote = 0
		case quote == '\'':
			word.WriteRune(ch)
		case ch == '\\':
			escaped, active = true, true
		case ch == '$' || ch == '`':
			return nil, fmt.Errorf("shell expansion requires manual review")
		case quote != 0:
			word.WriteRune(ch)
		case ch == '\'' || ch == '"':
			quote, active = ch, true
		case strings.ContainsRune(";&|<>*?~#()[]{}", ch):
			return nil, fmt.Errorf("shell operators require manual review")
		case unicode.IsSpace(ch):
			if active {
				words = append(words, word.String())
				word.Reset()
				active = false
			}
		default:
			word.WriteRune(ch)
			active = true
		}
	}
	if active {
		words = append(words, word.String())
	}
	if quote != 0 || escaped || len(words) == 0 || strings.ContainsRune(words[0], '=') {
		return nil, fmt.Errorf("command requires manual review")
	}
	switch filepath.Base(words[0]) {
	case "sh", "bash", "zsh", "dash", "ksh", "fish", "csh", "tcsh":
		for _, arg := range words[1:] {
			if arg == "--command" || strings.HasPrefix(arg, "--command=") ||
				(strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && strings.Contains(arg, "c")) {
				return nil, fmt.Errorf("shell command strings require manual review")
			}
		}
	}
	return words, nil
}
