package inventory

import (
	"github.com/kevintherm/devkit/core/boundary"
	"github.com/kevintherm/devkit/modules/roadrunner"
)

func runtimes() []boundary.Module {
	return []boundary.Module{
		{Name: "node", Kind: "runtime", Phase: 3, Runtime: "node", AppDir: "nodejs", NestedApps: true, Formula: "node", Catalog: "node",
			Prefixes: []string{"nodejs"}, Bins: map[string][]string{"node": {"bin/node"}, "npm": {"bin/npm"}, "npx": {"bin/npx"}}},
		{Name: "go", Kind: "runtime", Phase: 3, Runtime: "go", RuntimeHome: "GOROOT", Formula: "go", Catalog: "golang",
			Prefixes: []string{"static-go"}, Bins: map[string][]string{"go": {"libexec/bin/go", "bin/go"}, "gofmt": {"libexec/bin/gofmt", "bin/gofmt"}}},
		{Name: "java", Kind: "runtime", Phase: 3, Runtime: "java", RuntimeHome: "JAVA_HOME", Formula: "openjdk", Catalog: "java",
			Prefixes: []string{"static-java", "static-jdk", "openjdk", "static-openjdk", "static-OpenJDK", "static-temurin", "static-Temurin", "static-Java"},
			Bins: map[string][]string{
				"java":  {"libexec/openjdk.jdk/Contents/Home/bin/java", "Contents/Home/bin/java", "bin/java"},
				"javac": {"libexec/openjdk.jdk/Contents/Home/bin/javac", "Contents/Home/bin/javac", "bin/javac"},
			}},
		{Name: "rust", Kind: "runtime", Phase: 3, Runtime: "rustc", NestedApps: true, Formula: "rust", Catalog: "rust",
			Bins: map[string][]string{"rustc": {"bin/rustc"}, "cargo": {"bin/cargo", "cargo/bin/cargo"}}},
		{Name: "swoole-cli", Kind: "runtime", Phase: 3, Runtime: "swoole-cli", NestedApps: true, Formula: "swoole-cli", Catalog: "swoole-cli",
			Bins: map[string][]string{"swoole-cli": {"bin/swoole-cli", "swoole-cli"}}},
		{Name: "roadrunner", Kind: "service", Phase: 3, Formula: "roadrunner", Catalog: "roadrunner",
			NestedApps: true, Service: roadrunner.Service(), Bins: map[string][]string{"rr": {"bin/rr", "rr"}}},
	}
}
