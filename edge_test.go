package yaml

import (
	"encoding/json"
	"testing"
)

// Blank lines before the first line of a folded scalar are line breaks of
// the value, as they are in a literal one.
func TestFoldedScalarKeepsLeadingBlankLines(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"a: >\n\n  x\n", "\nx\n"},
		{"a: >\n\n\n  x\n  y\n", "\n\nx y\n"},
		{"a: >-\n\n  x\n\n\n  y\n", "\nx\n\ny"},
		{"a: >\n  \n  x\n", "\nx\n"},
		{"a: >+\n\n  x\n\n", "\nx\n\n"},
		{"- >\n\n x\n", "\nx\n"},

		// Nothing but blank lines: kept only when asked to.
		{"a: >+\n\n\nb: 1\n", "\n\n"},
		{"a: >\n\n\nb: 1\n", ""},
		{"a: >-\n\n\nb: 1\n", ""},

		// What was right before stays as it was.
		{"a: >\n  x\n  y\n", "x y\n"},
		{"a: >\n  one\n  two\n\n  three\n   indented\n  four\n", "one two\nthree\n indented\nfour\n"},
		{"a: >\n  x\n\n   y\n\n  z\n", "x\n\n y\n\nz\n"},
		{"a: |\n\n  x\n", "\nx\n"},
		{"a: |-\n\n  x\n\n", "\nx"},
	} {
		var got any
		if err := UnmarshalString(c.src, &got); err != nil {
			t.Errorf("%q: %v", c.src, err)
			continue
		}
		var s string
		switch v := got.(type) {
		case map[string]any:
			s, _ = v["a"].(string)
		case []any:
			s, _ = v[0].(string)
		}
		if s != c.want {
			t.Errorf("%q = %q, want %q", c.src, s, c.want)
		}
	}
}

// A character written as a surrogate pair of \u escapes is one character,
// which is how JSON spells anything outside the basic plane.
func TestSurrogatePairEscape(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{`a: "\ud83d\ude00"`, "\U0001F600"},
		{`a: "x\uD83D\uDE00y"`, "x\U0001F600y"},
		{`a: "\ud834\udd1e and \ud83d\ude00"`, "\U0001D11E and \U0001F600"},
		{`a: "\U0001F600"`, "\U0001F600"},
		{`a: "\u00e9"`, "\u00e9"},

		// Half a pair stands for nothing and becomes the replacement
		// character, as encoding/json has it.
		{`a: "\ud83d"`, "\ufffd"},
		{`a: "\ude00"`, "\ufffd"},
		{`a: "\ud83dx"`, "\ufffdx"},
		{`a: "\ud83d\u0041"`, "\ufffdA"},
		{`a: "\ud83d\ud83d\ude00"`, "\ufffd\U0001F600"},
		{`a: "\ude00\ud83d"`, "\ufffd\ufffd"},
	} {
		var got map[string]string
		if err := UnmarshalString(c.src, &got); err != nil {
			t.Errorf("%s: %v", c.src, err)
			continue
		}
		if got["a"] != c.want {
			t.Errorf("%s = %q, want %q", c.src, got["a"], c.want)
		}
	}

	for _, src := range []string{`a: "\ud83d\u"`, `a: "\ud83d\uZZZZ"`, `a: "\ud83d\ude0"`} {
		var got any
		if err := UnmarshalString(src, &got); err == nil {
			t.Errorf("%s: a broken escape was read as %v", src, got)
		}
	}
}

// A JSON document reads the same as encoding/json reads it.
func TestJSONDocumentsReadAlike(t *testing.T) {
	for _, src := range []string{
		`{"name": "caf\u00e9 \ud83d\ude00", "tags": ["a", "b"], "n": 1.5, "ok": true, "none": null}`,
		`{"nested": {"list": [1, 2, {"k": "v\n\t\"q\" \\ \/"}], "empty": {}, "arr": []}}`,
		`["\ud834\udd1e", "\u2028", -0.5, 1e3, 12345678]`,
	} {
		var fromJSON, fromYAML any
		if err := json.Unmarshal([]byte(src), &fromJSON); err != nil {
			t.Fatal(err)
		}
		if err := UnmarshalString(src, &fromYAML); err != nil {
			t.Errorf("%s: %v", src, err)
			continue
		}
		a, _ := json.Marshal(fromJSON)
		b, _ := json.Marshal(fromYAML)
		if string(a) != string(b) {
			t.Errorf("%s\n json: %s\n yaml: %s", src, a, b)
		}
	}
}

// The last line of a document may end without a line break, and then the
// value has none to keep. A line of white space is empty only up to the
// indentation of the scalar; what follows the indentation is text.
func TestBlockScalarEndAndWhiteSpace(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"a: >\n\n  x", "\nx"},
		{"a: >\n\n  x\n", "\nx\n"},
		{"a: >+\n\n  x", "\nx"},
		{"a: >2\n    \n  x\n", "  \nx\n"},
		{"a: |\n  x", "x"},
		{"a: |\n  x\n", "x\n"},
		{"a: |+\n  x\n\n", "x\n\n"},
		{"a: |+\n  x\n", "x\n"},
		{"a: |-\n  x", "x"},
		{"a: >-\n  x\n\nb: 1\n", "x"},
		{"a: >\n  x\nb: 1", "x\n"},
		{"a: |\n  x\n    \nb: 1\n", "x\n  \n"},
		{"a: |\n  x\n    \n", "x\n  \n"},
		{"a: |\n  x\n    ", "x\n  "},
		{"a: >\n  x\n    \n  y\n", "x\n  \ny\n"},
		{"a: |+\n  x\n  ", "x\n"},
		{"a: |\n  x\n\n", "x\n"},
		{"a: |+\n  x\n\n\n", "x\n\n\n"},
		{"a: >\n  x\n  y", "x y"},
		{"a: |2\n    \n  x\n", "  \nx\n"},
		{"a: |\n  x\n \nb: 1\n", "x\n"},
		{"a: |\n  \t\n  x\n", "\t\nx\n"},
		{"a: |\n  \t\n", "\t\n"},
		{"a: |2\n  \t\n", "\t\n"},
		{"a: |\n  \u00a0\n", "\u00a0\n"},
		{"a: >\n  \u00a0\n  x\n", "\u00a0 x\n"},
		{"a: |\n  \tx\n", "\tx\n"},
		{"a: |2\n  \tx\n", "\tx\n"},
		{"a: >2\n  \tx\n  y\n", "\tx\ny\n"},
		{"a: |2-\n  x\n  \ty\nb: 1", "x\n\ty"},
		{"a: >\n \n  \t\n  x\n", "\n\t\nx\n"},
		{"a: |2\n  x\n # end\nb: 1\n", "x\n"},
		{"a: |+\n    \n  # end\nb: 1\n", "\n"},
		{"a: |2\n  x\n # end\n  \t\nb: 1\n", "x\n"},
		{"a: >+\n\n", "\n"},
		{"a: |+\n\n\n", "\n\n"},
	} {
		var got map[string]any
		if err := UnmarshalString(c.src, &got); err != nil {
			t.Errorf("%q: %v", c.src, err)
			continue
		}
		if s, _ := got["a"].(string); s != c.want {
			t.Errorf("%q: got %q, want %q", c.src, s, c.want)
		}
	}
}

func TestBlockScalarInvalidIndent(t *testing.T) {
	for _, src := range []string{
		"a: |\n    \n  x\n",
		"a: >\n   \n \n  x\n",
		"a: |\n\t\n",
		"a: |2\n \t\n",
		"a: >2\n \tx\n",
		"a: |\n  x\n \ty\n",
		"a: |\n  x\n\u00a0\n",
	} {
		var got map[string]any
		if err := UnmarshalString(src, &got); err == nil {
			t.Errorf("%q: expected an indentation error, got %v", src, got)
		}
	}
}
