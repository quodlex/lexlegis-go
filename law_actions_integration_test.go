package lexlegis_test

import "testing"

// LA-2.
func TestLawActions(t *testing.T) {
	r := runFixture(t, "law_actions")
	r.exit(t, 1)
	r.passed(t, "order")
	for law, part := range map[string]string{
		"no_action":      "no action",
		"empty_actions":  "no action",
		"repeated_name":  "the name is repeated",
		"zero_action":    "zero ActionDef",
		"empty_name":     "empty name",
		"nil_call":       "call is nil",
		"not_function":   "call is int",
		"variadic":       "variadic",
		"count":          "0 parameters",
		"type":           "parameter 1 is int64, but input a gives int",
		"two_results":    "nothing or one error",
		"concrete_error": "nothing or one error",
		"empty_input":    "empty name",
		"repeated_input": "input name n is repeated",
		"zero_generator": "zero gen.Generator",
		"range":          "min <= max",
		"choice_type":    "want a slice",
		"nil_list":       "nil function",
		"empty_list":     "empty list",
	} {
		r.configError(t, law, "law "+law, part)
	}
}
