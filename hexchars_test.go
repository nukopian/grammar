package grammar

import (
	"strings"
	"testing"
)

// Characters by their numbers, in a rule and in a character class, as Raku
// has them: outside a class, they don't fold case under :i.
func init() {
	rakuCases = append(rakuCases,
		rakuCase{Src: `grammar HexChars { token TOP { \x41 \x[42] \x[43, 44]+ } }`, Inputs: []string{"ABCDCD", "ABC", "abcd", "ABCD"}},
		rakuCase{Src: `grammar HexFold { token TOP { :i \x41 b <[\x[43]..\x[45]]> <[\x46]> } }`, Inputs: []string{"ABCF", "aBcf", "Abdf", "AbDF"}},
		rakuCase{Src: `grammar HexSet { token TOP { <[\x[41]..\x[43] \x[2D,5D] a..\x63]>+ } }`, Inputs: []string{"ABC", "A-]c", "D", "abcd", "b"}},
		rakuCase{Src: `grammar HexNot { token TOP { \X41 \X[42] <-[\x41..\x43]> <[\X41]> } }`, Inputs: []string{"BADB", "AADB", "BBDB", "BAAB", "BADA"}},
		rakuCase{Src: `grammar HexNotFold { token TOP { :i \X41 } }`, Inputs: []string{"a", "A", "b"}},
		rakuCase{Src: `grammar HexSetFold { token TOP { :i [ <[\x44 z]> | 1 <[\x43..\x45]> | 2 <-[\x44]> | 3 <[\X44]> | 4 <[a..z] - [\x44]> | 5 <[C..\x45]> ] } }`,
			Inputs: []string{"D", "d", "Z", "1D", "1d", "2D", "2d", "3D", "3d", "4D", "4d", "5d"}},
		rakuCase{Src: `grammar HexHigh { token TOP { <[\x[10000]..\x[EFFFF] \x[E9]]>+ \x[1F600] } }`, Inputs: []string{"é😀", "𐀀😀😀", "a😀"}},
		// The longest literal wins between alternatives that match as much.
		rakuCase{Src: `grammar HexLong { token TOP { [ <a> | <b> | <c> ] .* } ; token a { \w b } ; token b { \x[41,62] } ; token c { \x41 \w } }`, Inputs: []string{"Abc", "Acc", "xbc"}},
		rakuCase{Src: `grammar HexLongSet { token TOP { [ <a> | <b> ] .* } ; token a { \w b } ; token b { <[\x41]> b } }`, Inputs: []string{"Abc", "xbc"}},
		rakuCase{Src: `grammar HexTab { token TOP { \x9 <[\x[20]]> \x[7E] } }`, Inputs: []string{"\t ~", " \t~"}},
		// A character that Unicode's composed form changes, as the Kelvin sign
		// is a K there, is the one the text has. A range isn't changed.
		rakuCase{Src: `grammar HexKelvin { token TOP { 1 \x[212A] | 2 <[\x[212A] \x[212B]]> | 3 <-[\x[212A]]> | 4 \X[212A] | 5 <[\X[212A]]> | 6 <[\x[212A]..\x[212C]]> | 7 [ :i \x[212A] ] | 8 <[\x[40]..\x[212A]]> } }`,
			Inputs: []string{"1K", "1\u212a", "2K", "2Å", "2k", "3K", "3L", "4K", "4L", "5K", "5L", "6K", "6Å", "6\u212c", "7k", "7K", "8é", "8K", "8\u212c"}},
		rakuCase{Src: `grammar HexCompose { token TOP { 1 \x[41,301] | 2 <[\x[41,301]]> } }`, Inputs: []string{"1Á", "1A", "2Á", "2A"}},
	)
}

var hexMistakes = strings.Fields(`\x \xG \x[] \x[4G] \x[110000] \x[D800] \X[41,42] <[\x]> <[a..\x[41,42]]> <[\x[41]..`)

func TestHexMistakes(t *testing.T) {
	for _, body := range hexMistakes {
		if _, err := Compile("grammar G { token TOP { " + body + " } }"); err == nil {
			t.Errorf("%s compiles", body)
		} else {
			t.Log(err)
		}
	}
}
