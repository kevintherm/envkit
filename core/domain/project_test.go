package domain

import "testing"

func TestProjectRequiresAnAbsoluteDirectoryAndAnExplicitCommand(t *testing.T) {
	p := Project{Name: "my-project", Directory: "/src/my-project", Command: []string{"npm", "run", "dev"}, Ports: []uint16{5173}}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	p.Directory = "relative/path"
	if err := p.Validate(); err == nil {
		t.Fatal("accepted a relative working directory")
	}
	p.Directory, p.Command = "/src/my-project", nil
	if err := p.Validate(); err == nil {
		t.Fatal("accepted an empty command")
	}
}
