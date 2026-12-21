package domain

import (
	"strconv"
	"strings"
)

const DefaultHostsAddress = "127.0.0.1"

type HostEntry struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

func LoopbackIPv4(address string) bool {
	parts := strings.Split(address, ".")
	if len(parts) != 4 || parts[0] != "127" {
		return false
	}
	for _, part := range parts[1:] {
		value, err := strconv.ParseUint(part, 10, 8)
		if err != nil || strconv.FormatUint(value, 10) != part {
			return false
		}
	}
	return true
}
