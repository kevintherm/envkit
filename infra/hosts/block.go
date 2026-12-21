package hosts

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/kevintherm/envkit/core/domain"
)

const begin = "# DEVKIT-BEGIN"
const end = "# DEVKIT-END"

func replace(old string, entries []domain.HostEntry) (string, error) {
	addresses := make(map[string]string, len(entries))
	for _, entry := range entries {
		if !domain.Hostname(entry.Name) || !domain.LoopbackIPv4(entry.Address) {
			return "", fmt.Errorf("invalid hosts entry %q at %q", entry.Name, entry.Address)
		}
		if address, exists := addresses[entry.Name]; exists && address != entry.Address {
			return "", fmt.Errorf("conflicting envkit addresses for %s", entry.Name)
		}
		addresses[entry.Name] = entry.Address
	}
	newline := "\n"
	if strings.Contains(old, "\r\n") {
		newline = "\r\n"
	}
	var block strings.Builder
	if len(addresses) > 0 {
		block.WriteString(begin + newline)
		for _, name := range slices.Sorted(maps.Keys(addresses)) {
			block.WriteString(addresses[name] + " " + name + newline)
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
