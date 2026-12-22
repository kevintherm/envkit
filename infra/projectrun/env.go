package projectrun

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func readEnv(ctx context.Context, path string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil, fmt.Errorf("project environment file must be a regular file smaller than 1 MiB")
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return parseEnv(ctx, file)
}

func parseEnv(ctx context.Context, input io.Reader) ([]string, error) {
	var values []string
	keyPattern := regexp.MustCompile(`^[a-zA-Z_][a-zA-Z_0-9]*$`)
	sc := bufio.NewScanner(input)
	for line := 1; sc.Scan(); line++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		value := strings.TrimSpace(sc.Text())
		if value == "" || strings.HasPrefix(value, "#") {
			continue
		}
		key, raw, ok := strings.Cut(strings.TrimPrefix(value, "export "), "=")
		key, raw = strings.TrimSpace(key), strings.TrimSpace(raw)
		if !ok || !keyPattern.MatchString(key) {
			return nil, fmt.Errorf("invalid project environment assignment on line %d", line)
		}
		var err error
		switch {
		case strings.HasPrefix(raw, `"`):
			raw, err = strconv.Unquote(raw)
		case strings.HasPrefix(raw, `'`):
			if len(raw) < 2 || raw[len(raw)-1] != '\'' {
				err = fmt.Errorf("missing closing quote")
			} else {
				raw = raw[1 : len(raw)-1]
			}
		default:
			raw, _, _ = strings.Cut(raw, " #")
		}
		if err != nil || strings.ContainsRune(raw, 0) {
			return nil, fmt.Errorf("invalid project environment value on line %d", line)
		}
		values = append(values, key+"="+raw)
	}
	return values, sc.Err()
}
