package main

import (
	"bytes"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"
	"testing/fstest"
)

func TestModuleNotices(t *testing.T) {
	tree := fstest.MapFS{
		"LICENSE.txt":           {Data: []byte("module license\n")},
		"LICENSE.libyaml":       {Data: []byte("bundled library")},
		"NOTICE":                {Data: []byte("attribution")},
		"third_party/a/LICENSE": {Data: []byte("subtree terms")},
		"third_party/a/PATENTS": {Data: []byte("patent grant")},
		"README.md":             {Data: []byte("not a notice")},
	}
	var out bytes.Buffer
	if err := appendNotices(&out, "example.test v1.0.0", tree, true); err != nil {
		t.Fatal(err)
	}
	const want = "\n=== example.test v1.0.0 ===\n" +
		"\n--- LICENSE.libyaml ---\nbundled library\n" +
		"\n--- LICENSE.txt ---\nmodule license\n\n" +
		"\n--- NOTICE ---\nattribution\n" +
		"\n--- third_party/a/LICENSE ---\nsubtree terms\n" +
		"\n--- third_party/a/PATENTS ---\npatent grant\n"
	if out.String() != want {
		t.Fatalf("unexpected notices: %q", out.String())
	}
}

func TestRequiresRootLicense(t *testing.T) {
	for _, tree := range []fstest.MapFS{
		{"NOTICE": {Data: []byte("notice only")}},
		{"third_party/LICENSE": {Data: []byte("subtree only")}},
		{"LICENSE": {Data: []byte(" \n")}},
	} {
		if err := appendNotices(&bytes.Buffer{}, "example.test", tree, true); err == nil {
			t.Fatalf("accepted incomplete license tree: %v", tree)
		}
	}
}

func TestRejectsUnmatchedModules(t *testing.T) {
	deps := []*debug.Module{{Path: "example.test", Version: "v1.0.0", Sum: "h1:abc"}}
	for _, data := range []string{
		"",
		`{"Path":"other.test","Version":"v1.0.0","Sum":"h1:abc","Dir":"."}`,
		`{"Path":"example.test","Version":"v2.0.0","Sum":"h1:abc","Dir":"."}`,
		`{"Path":"example.test","Version":"v1.0.0","Sum":"h1:def","Dir":"."}`,
		`{"Path":"example.test","Version":"v1.0.0","Sum":"h1:abc"}`,
	} {
		if err := appendModules(&bytes.Buffer{}, deps, []byte(data)); err == nil || !strings.Contains(err.Error(), "no matching local module") && data != "" {
			t.Fatalf("expected module mismatch for %q, got %v", data, err)
		}
	}
}

func TestManagerBuild(t *testing.T) {
	t.Setenv("GOPROXY", "off")
	info := &debug.BuildInfo{
		GoVersion: runtime.Version(),
		Deps:      []*debug.Module{{Path: "github.com/optipod/optipod", Version: "(devel)"}},
	}
	var out bytes.Buffer
	if err := generate(&out, info); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "github.com/optipod/optipod") || !strings.Contains(out.String(), "--- LICENSE ---") {
		t.Error("expected the Go license only, without a third-party entry for the main module")
	}
}
