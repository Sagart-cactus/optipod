// Command notices prints the Go dependency notices for a built OptiPod executable.
// Run it from the same module checkout, with the same Go toolchain, as the build.
// It reads build metadata without executing the target, including cross-builds.
package main

import (
	"bytes"
	"debug/buildinfo"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime/debug"
	"strings"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: go run ./internal/tools/notices <Go binary>")
	}
	info, err := buildinfo.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "Go dependency notices for %s\n", filepath.Base(os.Args[1]))
	if err := generate(&out, info); err != nil {
		log.Fatal(err)
	}
	if _, err := out.WriteTo(os.Stdout); err != nil {
		log.Fatal(err)
	}
}

func generate(out *bytes.Buffer, info *debug.BuildInfo) error {
	env, err := exec.Command("go", "env", "-json", "GOROOT", "GOVERSION").Output()
	if err != nil {
		return fmt.Errorf("locating Go toolchain: %w", err)
	}
	var toolchain struct{ GOROOT, GOVERSION string }
	if err := json.Unmarshal(env, &toolchain); err != nil {
		return err
	}
	if info.GoVersion != toolchain.GOVERSION {
		return fmt.Errorf("binary built with %s, run notices with that toolchain", info.GoVersion)
	}
	if err := appendNotices(out, info.GoVersion, os.DirFS(toolchain.GOROOT), false); err != nil {
		return err
	}
	if len(info.Deps) == 0 {
		return nil
	}

	// Ask Go for the selected module directories, including escaped paths.
	// Using only linked modules avoids pulling test tools into the notices.
	args := []string{"list", "-mod=readonly", "-m", "-json", "--"}
	for _, dep := range info.Deps {
		if dep.Replace != nil {
			return fmt.Errorf("%s: replacement module requires manual review", dep.Path)
		}
		args = append(args, dep.Path)
	}
	cmd := exec.Command("go", args...)
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("listing linked modules: %w", err)
	}
	return appendModules(out, info.Deps, data)
}

func appendModules(out *bytes.Buffer, deps []*debug.Module, data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	for _, dep := range deps {
		var mod struct {
			Path, Version, Sum, Dir string
			Main                    bool
		}
		if err := decoder.Decode(&mod); err != nil {
			return fmt.Errorf("%s: reading module details: %w", dep.Path, err)
		}
		// Building cmd/main.go as a file lists the local module as a
		// dependency. Its LICENSE is packaged separately in each image.
		if mod.Main && mod.Path == dep.Path && dep.Version == "(devel)" {
			continue
		}
		if mod.Dir == "" || mod.Path != dep.Path || mod.Version != dep.Version || mod.Sum == "" || mod.Sum != dep.Sum {
			return fmt.Errorf("no matching local module for %s %s", dep.Path, dep.Version)
		}
		if err := appendNotices(out, dep.Path+" "+dep.Version, os.DirFS(mod.Dir), true); err != nil {
			return err
		}
	}
	return nil
}

var noticeName = regexp.MustCompile(`(?i)^(licen[cs]e|copying|patents|notice|copyright)([._-].*)?$`)

// Include nested notices for bundled code. A nested license alone cannot
// establish that the module itself has a license.
func appendNotices(out *bytes.Buffer, name string, tree fs.FS, recursive bool) error {
	fmt.Fprintf(out, "\n=== %s ===\n", name)
	hasLicense := false
	err := fs.WalkDir(tree, ".", func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && file != "." && !recursive {
			return fs.SkipDir
		}
		if !entry.Type().IsRegular() || !noticeName.MatchString(entry.Name()) {
			return nil
		}
		data, err := fs.ReadFile(tree, file)
		if err != nil {
			return err
		}
		if len(bytes.TrimSpace(data)) == 0 {
			return fmt.Errorf("empty notice %s", file)
		}
		switch strings.ToUpper(file) {
		case "LICENSE", "LICENSE.TXT", "LICENSE.MD", "LICENCE", "COPYING":
			hasLicense = true
		}
		fmt.Fprintf(out, "\n--- %s ---\n%s\n", file, data)
		return nil
	})
	if err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if !hasLicense {
		return fmt.Errorf("%s: missing root license", name)
	}
	return nil
}
