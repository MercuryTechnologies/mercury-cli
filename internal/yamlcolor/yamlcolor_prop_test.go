package yamlcolor

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/goccy/go-yaml"
	"github.com/itchyny/json2yaml"
	"pgregory.net/rapid"
)

var testANSISGRRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripTestANSI(b []byte) []byte {
	return testANSISGRRe.ReplaceAll(b, nil)
}

func genJSONValue(depth int) *rapid.Generator[any] {
	scalar := rapid.OneOf(
		rapid.Just[any](nil),
		rapid.Custom(func(t *rapid.T) any { return rapid.Bool().Draw(t, "bool") }),
		rapid.Custom(func(t *rapid.T) any { return float64(rapid.IntRange(-10000, 10000).Draw(t, "int")) }),
		rapid.Custom(func(t *rapid.T) any {
			return rapid.OneOf(
				rapid.String(),
				rapid.SampledFrom([]string{
					"\x00", "\x01\x02\x1b", "\x1f", "\x7f",
					`a"b\c`, "\u0085", "\u2028", "\U0001f680",
					"true", "null", "42", "", "line1\nline2",
				}),
			).Draw(t, "str")
		}),
	)
	if depth <= 0 {
		return scalar
	}
	child := genJSONValue(depth - 1)
	return rapid.OneOf(
		scalar,
		rapid.Custom(func(t *rapid.T) any {
			n := rapid.IntRange(0, 4).Draw(t, "arrLen")
			out := make([]any, n)
			for i := range n {
				out[i] = child.Draw(t, "elem")
			}
			return out
		}),
		rapid.Custom(func(t *rapid.T) any {
			n := rapid.IntRange(0, 4).Draw(t, "mapLen")
			out := make(map[string]any, n)
			for range n {
				k := rapid.OneOf(
					rapid.StringMatching(`[A-Za-z_][A-Za-z0-9_-]{0,8}`),
					rapid.String(),
				).Draw(t, "key")
				out[k] = child.Draw(t, "val")
			}
			return out
		}),
	)
}

func TestColorJSON2YAMLPreservationProp(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		val := genJSONValue(2).Draw(t, "val")
		rawJSON, err := json.Marshal(val)
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}

		var yamlBuf strings.Builder
		yamlBuf.WriteString("---\n")
		if err := json2yaml.Convert(&yamlBuf, bytes.NewReader(rawJSON)); err != nil {
			t.Fatalf("json2yaml.Convert(%s): %v", rawJSON, err)
		}
		yamlBytes := []byte(yamlBuf.String())

		colored := Color(yamlBytes)
		stripped := stripTestANSI(colored)

		if !bytes.Equal(stripped, yamlBytes) {
			t.Fatalf("stripANSI(Color(yaml)) differed from input:\njson:  %s\nin:    %q\ngot:   %q", rawJSON, yamlBytes, stripped)
		}
		if len(yamlBytes) > 0 && yamlBytes[len(yamlBytes)-1] == '\n' && (len(colored) == 0 || colored[len(colored)-1] != '\n') {
			t.Fatalf("Color dropped trailing newline for %q", yamlBytes)
		}

		var decoded any
		if err := yaml.Unmarshal(stripped, &decoded); err != nil {
			t.Fatalf("yaml.Unmarshal(stripped) failed for json %s:\nyaml: %q\nerr:  %v", rawJSON, stripped, err)
		}
		reJSON, err := json.Marshal(decoded)
		if err != nil {
			t.Fatalf("json.Marshal(decoded): %v", err)
		}
		var wantNorm, gotNorm any
		if err := json.Unmarshal(rawJSON, &wantNorm); err != nil {
			t.Fatalf("json.Unmarshal(raw): %v", err)
		}
		if err := json.Unmarshal(reJSON, &gotNorm); err != nil {
			t.Fatalf("json.Unmarshal(reJSON): %v", err)
		}
		wantCanonical, _ := json.Marshal(wantNorm)
		gotCanonical, _ := json.Marshal(gotNorm)
		if !bytes.Equal(wantCanonical, gotCanonical) {
			t.Fatalf("round-trip mismatch:\nwant: %s\ngot:  %s\nyaml: %q", wantCanonical, gotCanonical, stripped)
		}
	})
}

func TestColorHighlightsPlainYAMLProp(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		key := rapid.StringMatching(`[a-z][a-z0-9_]{0,10}`).Draw(t, "key")
		val := rapid.StringMatching(`[a-zA-Z][a-zA-Z0-9]{0,12}`).Draw(t, "val")
		count := rapid.IntRange(0, 9999).Draw(t, "count")
		flag := rapid.Bool().Draw(t, "flag")

		rawJSON, err := json.Marshal(map[string]any{
			key:     val,
			"count": count,
			"flag":  flag,
		})
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}
		var yamlBuf strings.Builder
		yamlBuf.WriteString("---\n")
		if err := json2yaml.Convert(&yamlBuf, bytes.NewReader(rawJSON)); err != nil {
			t.Fatalf("json2yaml.Convert: %v", err)
		}
		src := []byte(yamlBuf.String())

		colored := Color(src)
		if bytes.Equal(colored, src) {
			t.Fatalf("Color unexpectedly skipped ANSI highlighting for plain YAML:\n%s", src)
		}
		if !bytes.Equal(stripTestANSI(colored), src) {
			t.Fatalf("stripANSI(Color(src)) != src:\nin:  %q\ngot: %q", src, stripTestANSI(colored))
		}
	})
}

func TestColorArbitraryBytesProp(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		src := rapid.SliceOfN(rapid.Byte(), 0, 128).Draw(t, "src")
		colored := Color(src)

		if !bytes.Equal(stripTestANSI(colored), stripTestANSI(src)) {
			t.Fatalf("stripANSI(Color(src)) != stripANSI(src):\nin:  %q\ngot: %q", src, colored)
		}
		if len(src) > 0 && src[len(src)-1] == '\n' && (len(colored) == 0 || colored[len(colored)-1] != '\n') {
			t.Fatalf("Color dropped trailing newline for %q", src)
		}
	})
}
