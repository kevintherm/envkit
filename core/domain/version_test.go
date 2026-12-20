package domain

import "testing"

func TestVersionOrdering(t *testing.T) {
	revision, err := ParseVersion("8.3.36_1")
	if err != nil {
		t.Fatal(err)
	}
	base, _ := ParseVersion("8.3.36")
	next, _ := ParseVersion("8.3.100")
	if revision.MajorMinor() != "8.3" || revision.Compare(base) <= 0 || revision.Compare(next) >= 0 {
		t.Fatal("incorrect Homebrew revision ordering")
	}
	pre, _ := ParseVersion("v8.3.36-rc.2")
	if pre.Compare(base) >= 0 {
		t.Fatal("prerelease must sort before release")
	}
}
