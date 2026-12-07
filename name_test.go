package lexlegis

import (
	"reflect"
	"strings"
	"testing"
)

type (
	BalanceNeverNegativeLaw struct{}
	HTTPRetryLaw            struct{}
	OAuth2TokenLaw          struct{}
	LoginTest               struct{}
	Balance_NeverLaw        struct{}
	Double__UnderLaw        struct{}
	LawfulLawLaw            struct{}
	Law_                    struct{}
	ÉtatLaw                 struct{} //nolint:asciicheck // the test needs a type name that is not ASCII.
	Generic[T any]          struct{}
	namedInt                int
)

type EmptyName struct{}

func TestLawName(t *testing.T) {
	// A type named exactly Law would hide the Law interface at package level.
	type Law struct{}
	tests := []struct {
		typ  reflect.Type
		name string // empty: a configuration error
	}{
		{reflect.TypeFor[*BalanceNeverNegativeLaw](), "balance_never_negative"},
		{reflect.TypeFor[*HTTPRetryLaw](), "http_retry"},
		{reflect.TypeFor[*OAuth2TokenLaw](), "o_auth2_token"},
		{reflect.TypeFor[*LoginTest](), "login_test"},
		{reflect.TypeFor[*Balance_NeverLaw](), "balance_never"},
		{reflect.TypeFor[*Double__UnderLaw](), "double__under"},
		{reflect.TypeFor[*LawfulLawLaw](), "lawful_law"},
		{reflect.TypeFor[*Law_](), "law_"},
		{reflect.TypeFor[*ÉtatLaw](), "état"},
		{reflect.TypeFor[*Law](), ""},
		{reflect.TypeFor[EmptyName](), ""},
		{reflect.TypeFor[*Generic[int]](), ""},
		{reflect.TypeFor[*namedInt](), ""},
		{reflect.TypeFor[*struct{}](), ""},
		{reflect.TypeFor[**EmptyName](), ""},
		{reflect.TypeFor[interface{ Given() error }](), ""},
	}
	for _, tt := range tests {
		got, err := lawName(tt.typ)
		if got != tt.name || (err == nil) != (tt.name != "") {
			t.Errorf("lawName(%s) = %q, %v, want %q", tt.typ, got, err, tt.name)
		}
		if err != nil && (!strings.HasPrefix(err.Error(), "lexlegis: configuration error: law type "+tt.typ.String()) ||
			!strings.Contains(err.Error(), "want")) {
			t.Errorf("lawName(%s): message %q", tt.typ, err)
		}
	}
}
