package conenv

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCopyScript(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", root)
	t.Setenv("USERPROFILE", root)
	const script = "#!/bin/sh\necho '$HOME {{ .missing }}'\n"
	source := filepath.Join(root, "script")
	target := filepath.Join(root, "bin", "script")
	if err := os.WriteFile(source, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	file := ManagedFile{Source: source, Target: target, Mode: "copy", Executable: true}
	r := &Resolved{Root: root, Components: []NamedComponent{
		{Name: "bin", Component: Component{Files: []ManagedFile{file}}},
	}}
	apply := func() {
		t.Helper()
		plan, err := BuildPlan(r)
		if err != nil || len(plan.Actions) != 1 {
			t.Fatalf("expected one copy: %v, %v", plan, err)
		}
		if _, err := Apply(plan); err != nil {
			t.Fatal(err)
		}
		if !InspectStatus(r).InSync {
			t.Fatal("copy still drifted after apply")
		}
	}
	apply()
	if data, err := os.ReadFile(target); err != nil || string(data) != script {
		t.Fatalf("copied %q: %v", data, err)
	}
	if runtime.GOOS == "windows" {
		return
	}
	if err := os.Chmod(target, 0o644); err != nil {
		t.Fatal(err)
	}
	apply()
	if info, err := os.Stat(target); err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("executable: %v, %v", info, err)
	}
	r.Components[0].Files[0].Sensitive = true
	apply()
	if info, err := os.Stat(target); err != nil || info.Mode().Perm() != 0o700 {
		t.Fatalf("sensitive executable: %v, %v", info, err)
	}
}
