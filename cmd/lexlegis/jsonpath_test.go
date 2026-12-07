package main

import (
	"os"
	"path/filepath"
	"testing"
)

// RP-8 and the behavior case Other file.
func TestJSONPath(t *testing.T) {
	dir := t.TempDir()
	write := func(name, text string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	marker := filepath.Join(dir, "marker")
	env := []string{"MARKER=" + marker}

	report := write("old.json", `{"laws":[{}],"spec":"0.0"}`)
	link := filepath.Join(dir, "link")
	if err := os.Symlink(report, link); err != nil {
		t.Fatal(err)
	}
	kept := map[string]string{
		write("text", "notes"):                             "notes",
		write("empty", ""):                                 "",
		write("extra", `{"spec":"0.1","laws":[],"x":1}`):   `{"spec":"0.1","laws":[],"x":1}`,
		write("other", `{"spec":"0.1"}`):                   `{"spec":"0.1"}`,
		write("trailing", `{"spec":"0.1","laws":[]} more`): `{"spec":"0.1","laws":[]} more`,
		link: `{"laws":[{}],"spec":"0.0"}`,
	}
	paths := make([]string, 2, 2+len(kept))
	paths[0], paths[1] = dir, filepath.Join(dir, "no", "report.json")
	for path := range kept {
		paths = append(paths, path)
	}
	for _, path := range paths {
		r := lexlegis(t, "marker", env, "--json="+path)
		r.exit(t, 2)
		holds(t, "stderr", r.stderr, "--json: ")
		if r.stdout != "" {
			t.Errorf("%s: a report: %q", path, r.stdout)
		}
		noFile(t, marker)
	}
	for path, text := range kept {
		if data := readFile(t, path); string(data) != text {
			t.Errorf("%s changed: %q", path, data)
		}
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Error("the link is gone:", err)
	}

	// An old report is removed, also when this execution writes none.
	lexlegis(t, "partial", nil, "--json="+report).exit(t, 2)
	noFile(t, report)
}

// RP-8: the write fails after the laws ran.
func TestJSONWriteFails(t *testing.T) {
	path := jsonFile(t)
	r := lexlegis(t, "reports", []string{"JSONDIR=" + path}, "--json="+path)
	r.exit(t, 2)
	holds(t, "stderr", r.stderr, "--json: ")
	holds(t, "stdout", r.stdout, "Incomplete", "Exit 2.")
	if files, err := os.ReadDir(filepath.Dir(path)); err != nil || len(files) != 1 || !files[0].IsDir() {
		t.Errorf("a partial file remains: %v %v", files, err)
	}
}

// RP-8.
func TestJSONNotWritable(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can write to each directory")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o500); err != nil { //nolint:gosec // G302: the test removes the write bit of a directory, and the directory needs the x bit.
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chmod(dir, 0o700); err != nil { //nolint:gosec // G302: see above; the directory needs the x bit.
			t.Error(err)
		}
	})
	marker := filepath.Join(t.TempDir(), "marker")
	r := lexlegis(t, "marker", []string{"MARKER=" + marker}, "--json="+filepath.Join(dir, "r.json"))
	r.exit(t, 2)
	noFile(t, marker)
}
