package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Check the production imports of both standalone agent images. The shared
// console protocol is expected, but the server and its database driver are not.
func TestStandaloneAgentDependencies(t *testing.T) {
	for _, arch := range []string{"amd64", "arm64"} {
		t.Run(arch, func(t *testing.T) {
			cmd := exec.Command("go", "list", "-mod=readonly", "-deps", ".")
			cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS=linux", "GOARCH="+arch)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("listing agent dependencies: %v\n%s", err, out)
			}
			for pkg := range strings.FieldsSeq(string(out)) {
				if pkg == "github.com/optipod/optipod/internal/console" || strings.HasPrefix(pkg, "github.com/jackc/") {
					t.Errorf("standalone agent depends on server package %s", pkg)
				}
			}
		})
	}
}
