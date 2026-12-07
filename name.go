package lexlegis

import (
	"reflect"
	"strings"
	"unicode"
)

// lawName returns the name of the law type t, which must be a pointer to a
// named struct that is not generic.
func lawName(t reflect.Type) (string, error) {
	// A generic type has its type arguments in brackets in its name.
	if t.Kind() != reflect.Pointer || t.Elem().Kind() != reflect.Struct ||
		t.Elem().Name() == "" || strings.Contains(t.Elem().Name(), "[") {
		return "", configErrorf("law type "+t.String(), "want a pointer to a named struct that is not generic")
	}
	name := snakeCase(strings.TrimSuffix(t.Elem().Name(), "Law"))
	if name == "" {
		return "", configErrorf("law type "+t.String(), "the law name is empty, want a type name such as BalanceNeverNegativeLaw")
	}
	return name, nil
}

// snakeCase applies the word rule of ADR 0002.
func snakeCase(s string) string {
	runes := []rune(s)
	var b strings.Builder
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) && runes[i-1] != '_' {
			prev := runes[i-1]
			endsGroup := unicode.IsUpper(prev) && i+1 < len(runes) && unicode.IsLower(runes[i+1])
			if unicode.IsLower(prev) || unicode.IsDigit(prev) || endsGroup {
				b.WriteByte('_')
			}
		}
		b.WriteRune(unicode.ToLower(r))
	}
	return b.String()
}
