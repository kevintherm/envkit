package online

import (
	"debug/elf"
	"debug/macho"
	"fmt"
	"io"
	"os"
	"runtime"
)

func checkExecutable(root *os.Root, name string) error {
	f, err := root.Open(name)
	if err != nil {
		return err
	}
	defer f.Close()
	var header [4]byte
	if _, err := io.ReadFull(f, header[:]); err != nil {
		return fmt.Errorf("read %s executable header: %w", name, err)
	}
	if header[0] == '#' && header[1] == '!' {
		return nil
	}
	if runtime.GOARCH != "arm64" && runtime.GOARCH != "amd64" {
		return fmt.Errorf("unsupported executable architecture %s", runtime.GOARCH)
	}
	switch runtime.GOOS {
	case "darwin":
		want := macho.CpuArm64
		if runtime.GOARCH == "amd64" {
			want = macho.CpuAmd64
		}
		if universal, err := macho.NewFatFile(f); err == nil {
			for _, arch := range universal.Arches {
				if arch.Cpu == want && arch.Type == macho.TypeExec {
					return nil
				}
			}
		}
		if native, err := macho.NewFile(f); err == nil && native.Cpu == want && native.Type == macho.TypeExec {
			return nil
		}
	case "linux":
		want := elf.EM_AARCH64
		if runtime.GOARCH == "amd64" {
			want = elf.EM_X86_64
		}
		if native, err := elf.NewFile(f); err == nil && native.Machine == want && (native.Type == elf.ET_EXEC || native.Type == elf.ET_DYN) {
			return nil
		}
	}
	return fmt.Errorf("%s is not an executable for %s/%s", name, runtime.GOOS, runtime.GOARCH)
}
