package roadrunner

import (
	"fmt"
	"strconv"
	"strings"
)

type project struct {
	command string
	static  bool
}

// Project files use a deliberately small YAML profile. Only settings
// regenerated below are accepted, so plugins cannot open unchecked listeners.
func parseProject(data []byte) (project, error) {
	var out project
	seen := make(map[string]bool)
	var section string
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		trim := strings.TrimSpace(line)
		if trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		key, raw, ok := strings.Cut(trim, ":")
		if !ok {
			return out, fmt.Errorf(".rr.yaml line %d: expected key: value", i+1)
		}
		key, raw = strings.TrimSpace(key), strings.TrimSpace(raw)
		indent := len(line) - len(strings.TrimLeft(line, " "))
		if indent != 0 && indent != 2 || strings.ContainsRune(line, '\t') {
			return out, fmt.Errorf(".rr.yaml line %d: use two-space indentation", i+1)
		}
		path := key
		if indent == 0 {
			section = key
		} else {
			path = section + "." + key
		}
		if seen[path] {
			return out, fmt.Errorf(".rr.yaml line %d: duplicate %s", i+1, path)
		}
		seen[path] = true
		var err error
		switch path {
		case "version":
			var value string
			value, err = scalar(raw)
			if err == nil && value != "3" {
				err = fmt.Errorf("expected config version 3")
			}
		case "server", "http", "fileserver":
			if raw != "" {
				err = fmt.Errorf("expected a section")
			}
			out.static = out.static || path == "fileserver"
		case "server.command":
			out.command, err = scalar(raw)
		case "server.relay":
			var value string
			value, err = scalar(raw)
			if err == nil && value != "pipes" {
				err = fmt.Errorf("only the pipes relay is supported")
			}
		case "http.address", "fileserver.address":
			_, err = scalar(raw)
		default:
			err = fmt.Errorf("unsupported setting %s", path)
		}
		if err != nil {
			return out, fmt.Errorf(".rr.yaml line %d: %w", i+1, err)
		}
	}
	if !seen["version"] || out.static == (out.command != "") || (out.static && (seen["server"] || seen["http"])) {
		return out, fmt.Errorf(".rr.yaml requires version 3 and either an HTTP worker command or a fileserver section")
	}
	return out, nil
}

func scalar(value string) (string, error) {
	if value == "" || strings.ContainsAny(value[:1], "&*!|>{[") {
		return "", fmt.Errorf("expected a nonempty scalar")
	}
	if strings.HasPrefix(value, "\"") {
		return strconv.Unquote(value)
	}
	if strings.HasPrefix(value, "'") {
		if len(value) < 2 || !strings.HasSuffix(value, "'") {
			return "", fmt.Errorf("unterminated single-quoted scalar")
		}
		return strings.ReplaceAll(value[1:len(value)-1], "''", "'"), nil
	}
	value, _, _ = strings.Cut(value, " #")
	return strings.TrimSpace(value), nil
}
