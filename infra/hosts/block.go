package hosts

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
)

const begin = "# DEVKIT-BEGIN"
const end = "# DEVKIT-END"

func replace(old string, names []string) (string, error) {
	names = slices.Clone(names)
	slices.Sort(names)
	names = slices.Compact(names)
	for _, name := range names {
		if !domain.Hostname(name) {
			return "", fmt.Errorf("invalid hosts entry %q", name)
		}
	}
	newline := "\n"
	if strings.Contains(old, "\r\n") {
		newline = "\r\n"
	}
	var block strings.Builder
	if len(names) > 0 {
		block.WriteString(begin + newline)
		for _, name := range names {
			block.WriteString("127.0.0.1 " + name + newline)
		}
		block.WriteString(end + newline)
	}
	start, finish, offset := -1, -1, 0
	for line := range strings.SplitAfterSeq(old, "\n") {
		switch strings.TrimSpace(line) {
		case begin:
			if start != -1 {
				return "", fmt.Errorf("duplicate envkit hosts marker")
			}
			start = offset
		case end:
			if start == -1 || finish != -1 {
				return "", fmt.Errorf("unmatched envkit hosts marker")
			}
			finish = offset + len(line)
		}
		offset += len(line)
	}
	if start >= 0 {
		if finish < 0 {
			return "", fmt.Errorf("unterminated envkit hosts block")
		}
		return old[:start] + block.String() + old[finish:], nil
	}
	if block.Len() == 0 {
		return old, nil
	}
	if old != "" && !strings.HasSuffix(old, "\n") {
		old += newline
	}
	return old + block.String(), nil
}
