package lexlegis_test

import "testing"

// LA-6 and the behavior case Changed declaration.
func TestLawIdentity(t *testing.T) {
	r := runFixture(t, "law_identity")
	r.exit(t, 1)
	r.passed(t, "computed_values")
	if code, law := runCommand(t, "law_identity", "changed_declaration"); code != 2 || law != nil {
		t.Errorf("command: exit %d, JSON law %+v; want exit 2 and no file", code, law)
	}
	for law, part := range map[string]string{
		"changed_declaration": "gen.Int(0, ",
		"names":               "it was a before",
		"order":               "it was a before",
		"input_name":          "input b",
		"type":                "a fixed list of 1 string",
		"length":              "a fixed list of 2 int",
		"fixed":               "a computed list of int",
	} {
		r.configError(t, law, "law "+law, part)
	}
}
