package lexlegis_test

import (
	"strings"
	"testing"
)

// LA-1.
func TestLawDeclare(t *testing.T) {
	r := runFixture(t, "law_declare")
	r.exit(t, 1)
	wallet := r.record(t, "balance_never_negative")
	if wallet.Reason != "check" || !strings.Contains(wallet.Message, "balance is -1") {
		t.Errorf("wallet: %+v", wallet)
	}
	r.passed(t, "corrected_wallet", "generated_input", "size_zero", "embeds")
	r.configError(t, "lexlegis.Law", "lexlegis.Law", "pointer to a named struct")
	r.configError(t, "laws_test.NonPointerLaw", "NonPointerLaw", "pointer to a named struct")
	r.configError(t, "nil", "returned nil")
	r.configError(t, "reused", "same pointer")
	r.configError(t, "panics", "factory panic: no law")
	r.configError(t, "exits", "runtime.Goexit")
	r.didNotRun(t, "skips", "skipped")
	r.holds(t, "--- SKIP: TestSkipsLaw")
	if strings.Contains(r.output, "factory was used") || strings.Contains(r.records["skips"].Cause, "configuration") {
		t.Error("a factory ran for a wrong law type, or a skip is a configuration error")
	}
}

// LA-1.
func TestLawWithoutAMethodDoesNotBuild(t *testing.T) {
	r := runFixture(t, "law_missing_method")
	r.exit(t, 1)
	r.holds(t, "missing method Check", "[build failed]")
}
