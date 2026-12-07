package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Escape replaces each rune that is not printable with its Go form. Line breaks
// stay.
func Escape(s string) string {
	var b strings.Builder
	for len(s) > 0 {
		r, size := utf8.DecodeRuneInString(s)
		switch {
		case r == utf8.RuneError && size == 1:
			fmt.Fprintf(&b, `\x%02x`, s[0])
		case r == '\n' || unicode.IsPrint(r):
			b.WriteString(s[:size])
		default:
			q := strconv.QuoteRune(r)
			b.WriteString(q[1 : len(q)-1])
		}
		s = s[size:]
	}
	return b.String()
}

// EscapeName is Escape for a name, in which a line break is escaped too.
func EscapeName(s string) string { return strings.ReplaceAll(Escape(s), "\n", `\n`) }

// Encode returns the JSON of an input value, or the JSON string of its Go type
// if the value cannot be encoded.
func Encode(v any) (raw json.RawMessage) {
	defer func() {
		// A MarshalJSON or MarshalText method of the value can panic.
		if recover() != nil {
			raw = typeName(v)
		}
	}()
	raw, err := Marshal(v)
	if err != nil {
		raw = typeName(v)
	}
	return raw
}

// typeName is the JSON string of the Go type of v.
func typeName(v any) json.RawMessage {
	raw, err := Marshal(fmt.Sprintf("%T", v))
	if err != nil { // a string always encodes, so this does not happen
		return json.RawMessage(`"unknown"`)
	}
	return raw
}

// Marshal is json.Marshal without the escape of HTML characters.
func Marshal(v any) ([]byte, error) {
	var data bytes.Buffer
	e := json.NewEncoder(&data)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return nil, fmt.Errorf("encode: %w", err)
	}
	return bytes.TrimSuffix(data.Bytes(), []byte("\n")), nil
}

// FailureBlock is the text of a failed law. r must have a seed.
func FailureBlock(r Record) string {
	var b strings.Builder
	fmt.Fprintf(&b, "FAILED %s (%s), seed %d, %d runs", EscapeName(r.Law), r.Reason, *r.Seed, r.Runs)
	writeFailure(&b, "  ", r)
	return b.String()
}

// DidNotRunBlock is the text of a law that did not run: the cause, then the
// failure that the record keeps, if any.
func DidNotRunBlock(r Record) string {
	var b strings.Builder
	b.WriteString("DID NOT RUN " + EscapeName(r.Law))
	if r.Seed != nil {
		fmt.Fprintf(&b, ", seed %d", *r.Seed)
	}
	writeLines(&b, "  ", r.Cause)
	if r.Reason != "" {
		fmt.Fprintf(&b, "\n  failure before the stop (%s), %d runs", r.Reason, r.Runs)
		writeFailure(&b, "    ", r)
	}
	return b.String()
}

// writeLines writes each line of text with the indent of its block, so that no
// line of it can pass as a line of the report.
func writeLines(b *strings.Builder, indent, text string) {
	for line := range strings.SplitSeq(Escape(text), "\n") {
		b.WriteString("\n" + indent + line)
	}
}

func writeFailure(b *strings.Builder, indent string, r Record) {
	writeLines(b, indent, r.Message)
	if len(r.Steps) == 0 {
		b.WriteString("\n" + indent + "no step ran")
	}
	for i, s := range r.Steps {
		inputs := make([]string, len(s.Inputs))
		for j, in := range s.Inputs {
			inputs[j] = EscapeName(in.Name) + ": " + EscapeName(string(in.Value))
		}
		fmt.Fprintf(b, "\n%s%d. %s(%s)", indent, i+1, EscapeName(s.Action), strings.Join(inputs, ", "))
		if s.Rejected {
			b.WriteString(" (rejected)")
		}
	}
	if r.Seed != nil {
		fmt.Fprintf(b, "\n%sreplay: LEXLEGIS_SEED=%d go tool lexlegis --law=%s", indent, *r.Seed, EscapeName(r.Law))
	}
}
