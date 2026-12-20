package domain

import (
	"cmp"
	"fmt"
	"regexp"
	"strings"
)

type Version string

func ParseVersion(value string) (Version, error) {
	value = strings.TrimPrefix(value, "v")
	matched, _ := regexp.MatchString(`^[0-9]+(\.[0-9]+)*(-[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?(\+[0-9A-Za-z]+([.-][0-9A-Za-z]+)*)?(_[0-9]+)?$`, value)
	if !matched {
		return "", fmt.Errorf("invalid version %q", value)
	}
	return Version(value), nil
}

func (v Version) parts() (numbers, pre, revision string) {
	value, revision, _ := strings.Cut(string(v), "_")
	value, _, _ = strings.Cut(value, "+")
	numbers, pre, _ = strings.Cut(value, "-")
	return
}

func (v Version) MajorMinor() string {
	numbers, _, _ := v.parts()
	parts := strings.Split(numbers, ".")
	if len(parts) == 1 {
		return numbers + ".0"
	}
	return strings.Join(parts[:2], ".")
}

func (v Version) Compare(other Version) int {
	numbers, pre, revision := v.parts()
	otherNumbers, otherPre, otherRevision := other.parts()
	a, b := strings.Split(numbers, "."), strings.Split(otherNumbers, ".")
	for i := 0; i < max(len(a), len(b)); i++ {
		if result := compareDigits(component(a, i), component(b, i)); result != 0 {
			return result
		}
	}
	if pre != otherPre {
		if pre == "" {
			return 1
		}
		if otherPre == "" {
			return -1
		}
		return comparePrerelease(pre, otherPre)
	}
	return compareDigits(revision, otherRevision)
}

func comparePrerelease(a, b string) int {
	left, right := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < min(len(left), len(right)); i++ {
		x, y := left[i], right[i]
		xNumeric, yNumeric := digits(x), digits(y)
		result := cmp.Compare(x, y)
		switch {
		case xNumeric && yNumeric:
			result = compareDigits(x, y)
		case xNumeric:
			result = -1
		case yNumeric:
			result = 1
		}
		if result != 0 {
			return result
		}
	}
	return cmp.Compare(len(left), len(right))
}

func component(parts []string, i int) string {
	if i >= len(parts) {
		return ""
	}
	return parts[i]
}

func compareDigits(a, b string) int {
	a, b = strings.TrimLeft(a, "0"), strings.TrimLeft(b, "0")
	if result := cmp.Compare(len(a), len(b)); result != 0 {
		return result
	}
	return cmp.Compare(a, b)
}

func digits(s string) bool {
	return strings.Trim(s, "0123456789") == ""
}
