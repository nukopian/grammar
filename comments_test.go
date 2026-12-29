package grammar

import "testing"

// A # comment ends where Raku says a line does, at more than \n.
func init() {
	for name, end := range map[string]string{"LF": "\n", "CR": "\r", "CRLF": "\r\n", "VT": "\v", "FF": "\f", "NEL": "\u0085", "LS": "\u2028", "PS": "\u2029"} {
		rakuCases = append(rakuCases, rakuCase{
			Src:    "grammar Comment" + name + " { # one" + end + "token TOP { a # two" + end + "b } # three" + end + "token c { c } }",
			Inputs: []string{"a", "ab"},
		})
	}
}

func TestCommentsGoOn(t *testing.T) {
	for _, not := range []string{"\t", "\u00a0", "\x1c", "\u3000", "\\n"} {
		if _, err := Compile("grammar G { token TOP { a # b" + not + "} }"); err == nil {
			t.Errorf("%q ends a comment", not)
		}
	}
}
