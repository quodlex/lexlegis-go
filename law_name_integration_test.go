package lexlegis_test

import "testing"

// LA-7.
func TestLawNames(t *testing.T) {
	r := runFixture(t, "law_name")
	r.exit(t, 1)
	r.passed(t, "balance_never_negative", "http_retry", "o_auth2_token", "login_test", "balance_never")
	r.configError(t, "*laws_test.Law", "name is empty")
}
