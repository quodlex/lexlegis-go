package main

import (
	"errors"
	"math"
	"os"
	"strconv"
	"testing"
)

// RP-7.
func TestJSON(t *testing.T) {
	path := jsonFile(t)
	r := lexlegis(t, "reports", []string{"LEXLEGIS_SEED=9223372036854775807"}, "--json="+path)
	r.exit(t, 1)
	data := readFile(t, path)
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("mode of the report: %v %v", info.Mode(), err)
	}
	const seed = `"seed":9223372036854775807,"runs":3`
	want := `{"spec":"0.1","laws":[` +
		`{"name":"a_passes","status":"passed",` + seed + `},` +
		`{"name":"big","status":"failed","reason":"check","message":"<a&b>",` + seed +
		`,"steps":[{"action":"big","input":{"a":"<a&b>","z":` + strconv.Itoa(math.MaxInt) + `},"rejected":false}]},` +
		`{"name":"rejected","status":"failed","reason":"check","message":"broken",` + seed +
		`,"steps":[{"action":"break","input":{},"rejected":true}]},` +
		`{"name":"vacuous","status":"failed","reason":"vacuous","message":"no check verified anything. Use c.Verify in Check.",` + seed +
		`,"steps":[]}]}` + "\n"
	if string(data) != want {
		t.Errorf("file:\n%s\nwant:\n%s", data, want)
	}
	holds(t, "stdout", r.stdout, `big(z: 9223372036854775807, a: "<a&b>")`, "seed 9223372036854775807")

	// No --json writes no file.
	before, err := os.ReadDir("testdata/reports")
	if err != nil {
		t.Fatal(err)
	}
	lexlegis(t, "reports", nil).exit(t, 1)
	if after, err := os.ReadDir("testdata/reports"); err != nil || len(after) != len(before) {
		t.Errorf("new files: %v %v", after, err)
	}
}

// A relative path starts at the current directory.
func TestJSONRelative(t *testing.T) {
	const name = "relative-report.json"
	t.Cleanup(func() {
		if err := os.Remove("testdata/pass/" + name); err != nil && !errors.Is(err, os.ErrNotExist) {
			t.Error(err)
		}
	})
	lexlegis(t, "pass", nil, "--json="+name).exit(t, 0)
	if got := names(readJSON(t, "testdata/pass/"+name)); got != "a_passes passed" {
		t.Error(got)
	}
}
