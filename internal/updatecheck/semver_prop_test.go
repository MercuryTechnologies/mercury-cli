package updatecheck

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"pgregory.net/rapid"
)

var strictSemverRe = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

func TestParseSemverRoundTripProp(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		major := rapid.IntRange(0, math.MaxInt32).Draw(t, "major")
		minor := rapid.IntRange(0, math.MaxInt32).Draw(t, "minor")
		patch := rapid.IntRange(0, math.MaxInt32).Draw(t, "patch")
		padL := rapid.SampledFrom([]string{"", " ", "\t", "\n"}).Draw(t, "padL")
		padR := rapid.SampledFrom([]string{"", " ", "\t", "\n"}).Draw(t, "padR")

		raw := fmt.Sprintf("%s%d.%d.%d%s", padL, major, minor, patch, padR)
		got, ok := parseSemver(raw)
		if !ok {
			t.Fatalf("parseSemver(%q) returned ok=false, want true", raw)
		}
		want := semver{major: major, minor: minor, patch: patch}
		if got != want {
			t.Fatalf("parseSemver(%q) = %+v, want %+v", raw, got, want)
		}
	})
}

func TestParseSemverStrictGrammarProp(t *testing.T) {
	t.Parallel()
	rapid.Check(t, func(t *rapid.T) {
		s := rapid.OneOf(
			rapid.String(),
			rapid.StringMatching(`[ \t\n]{0,2}[v+-]?[0-9]{0,12}\.[+-]?[0-9]{0,12}\.[+-]?[0-9]{0,12}([-+][a-z0-9.]{0,6})?[ \t\n]{0,2}`),
		).Draw(t, "input")

		got, ok := parseSemver(s)
		trimmed := strings.TrimSpace(s)

		if ok {
			if !strictSemverRe.MatchString(trimmed) {
				t.Fatalf("parseSemver(%q) accepted non-strict input (trimmed %q)", s, trimmed)
			}
			parts := strings.Split(trimmed, ".")
			wantMajor, _ := strconv.Atoi(parts[0])
			wantMinor, _ := strconv.Atoi(parts[1])
			wantPatch, _ := strconv.Atoi(parts[2])
			want := semver{major: wantMajor, minor: wantMinor, patch: wantPatch}
			if got != want {
				t.Fatalf("parseSemver(%q) = %+v, want %+v", s, got, want)
			}
			return
		}

		if strictSemverRe.MatchString(trimmed) {
			parts := strings.Split(trimmed, ".")
			_, err0 := strconv.Atoi(parts[0])
			_, err1 := strconv.Atoi(parts[1])
			_, err2 := strconv.Atoi(parts[2])
			if err0 == nil && err1 == nil && err2 == nil {
				t.Fatalf("parseSemver(%q) rejected valid strict semver", s)
			}
		}
	})
}

func TestSemverLessStrictWeakOrderProp(t *testing.T) {
	t.Parallel()
	genSemver := rapid.Custom(func(t *rapid.T) semver {
		return semver{
			major: rapid.IntRange(0, 3).Draw(t, "major"),
			minor: rapid.IntRange(0, 3).Draw(t, "minor"),
			patch: rapid.IntRange(0, 3).Draw(t, "patch"),
		}
	})

	rapid.Check(t, func(t *rapid.T) {
		a := genSemver.Draw(t, "a")
		b := genSemver.Draw(t, "b")
		c := genSemver.Draw(t, "c")

		if a.less(a) {
			t.Fatalf("irreflexivity violated: %+v.less(%+v) = true", a, a)
		}
		if a.less(b) && b.less(a) {
			t.Fatalf("asymmetry violated for %+v and %+v", a, b)
		}
		if a.less(b) && b.less(c) && !a.less(c) {
			t.Fatalf("transitivity violated for %+v < %+v < %+v", a, b, c)
		}
		if a != b && a.less(b) == b.less(a) {
			t.Fatalf("totality violated for distinct %+v and %+v", a, b)
		}
	})
}
