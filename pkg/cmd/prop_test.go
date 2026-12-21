package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"unicode"

	"github.com/goccy/go-yaml"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
	"pgregory.net/rapid"
)

func runShowJSON(t *rapid.T, res gjson.Result, opts ShowJSONOpts) (stdout string, stderr string, err error) {
	r, w, pipeErr := os.Pipe()
	if pipeErr != nil {
		t.Fatalf("os.Pipe: %v", pipeErr)
	}
	defer r.Close()

	var errBuf bytes.Buffer
	opts.Stdout = w
	opts.Stderr = &errBuf
	err = ShowJSON(res, opts)
	w.Close()

	var outBuf bytes.Buffer
	_, _ = outBuf.ReadFrom(r)
	return outBuf.String(), errBuf.String(), err
}

func TestShowJSONTransformSingleApplyProp(t *testing.T) {
	t.Setenv("FORCE_COLOR", "0")

	rapid.Check(t, func(t *rapid.T) {
		key := rapid.StringMatching(`[a-z]{1,6}`).Draw(t, "key")
		leaf := rapid.StringMatching(`[a-z0-9]{1,12}`).Draw(t, "leaf")
		format := rapid.SampledFrom([]string{"auto", "json", "jsonl", "raw", "yaml"}).Draw(t, "format")

		// Self-similar nesting ({k: {k: leaf}}) distinguishes applying Transform once from two or three times.
		inner := map[string]any{key: leaf}
		outer := map[string]any{key: inner}
		raw, err := json.Marshal(outer)
		if err != nil {
			t.Fatalf("json.Marshal: %v", err)
		}

		stdout, _, err := runShowJSON(t, gjson.ParseBytes(raw), ShowJSONOpts{
			Format:    format,
			Transform: key,
		})
		if err != nil {
			t.Fatalf("ShowJSON(format=%q, transform=%q): %v", format, key, err)
		}

		var got any
		if format == "yaml" {
			if err := yaml.Unmarshal([]byte(stdout), &got); err != nil {
				t.Fatalf("yaml.Unmarshal(%q): %v", stdout, err)
			}
		} else {
			if err := json.Unmarshal([]byte(stdout), &got); err != nil {
				t.Fatalf("json.Unmarshal(%q): %v", stdout, err)
			}
		}

		if !reflect.DeepEqual(got, inner) {
			t.Fatalf("ShowJSON(format=%q, transform=%q) on %s produced %#v, want %#v", format, key, raw, got, inner)
		}
	})
}

func TestShowJSONEmptyArrayFormatProp(t *testing.T) {
	t.Setenv("FORCE_COLOR", "0")

	rapid.Check(t, func(t *rapid.T) {
		explicit := rapid.Bool().Draw(t, "explicit")
		rawOutput := rapid.Bool().Draw(t, "rawOutput")
		format := rapid.SampledFrom([]string{"auto", "json", "JSON", "jsonl", "raw", "yaml"}).Draw(t, "format")

		stdout, stderr, err := runShowJSON(t, gjson.Parse(`[]`), ShowJSONOpts{
			ExplicitFormat: explicit,
			Format:         format,
			RawOutput:      rawOutput,
		})
		if err != nil {
			t.Fatalf("ShowJSON([], explicit=%v, rawOutput=%v, format=%q): %v", explicit, rawOutput, format, err)
		}

		if explicit && strings.EqualFold(format, "json") {
			var parsed []any
			if err := json.Unmarshal([]byte(stdout), &parsed); err != nil {
				t.Fatalf("explicit --format json on [] produced invalid JSON %q: %v", stdout, err)
			}
			if len(parsed) != 0 {
				t.Fatalf("expected empty JSON array, got %v", parsed)
			}
			if stderr != "" {
				t.Fatalf("expected empty stderr for explicit --format json on [], got %q", stderr)
			}
		} else {
			if stdout != "" {
				t.Fatalf("expected empty stdout for [] with explicit=%v rawOutput=%v format=%q, got %q", explicit, rawOutput, format, stdout)
			}
			if stderr != noResultsMessage+"\n" {
				t.Fatalf("expected %q on opts.Stderr, got %q", noResultsMessage+"\n", stderr)
			}
		}
	})
}

func TestShowJSONIteratorExplicitJSONProp(t *testing.T) {
	t.Setenv("FORCE_COLOR", "0")

	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(0, 15).Draw(t, "itemCount")
		items := make([]map[string]any, n)
		for i := range n {
			items[i] = map[string]any{
				"id":   rapid.StringMatching(`[a-z0-9]{1,8}`).Draw(t, "id"),
				"rank": i,
			}
		}
		limit := rapid.Int64Range(-1, 20).Draw(t, "limit")
		transform := rapid.SampledFrom([]string{"", "id"}).Draw(t, "transform")

		r, w, err := os.Pipe()
		if err != nil {
			t.Fatalf("os.Pipe: %v", err)
		}
		defer r.Close()

		err = ShowJSONIterator(&sliceIterator[map[string]any]{items: items}, limit, ShowJSONOpts{
			ExplicitFormat: true,
			Format:         "json",
			Stderr:         io.Discard,
			Stdout:         w,
			Transform:      transform,
		})
		w.Close()
		if err != nil {
			t.Fatalf("ShowJSONIterator: %v", err)
		}

		var outBuf bytes.Buffer
		_, _ = outBuf.ReadFrom(r)

		var parsed []any
		if err := json.Unmarshal(outBuf.Bytes(), &parsed); err != nil {
			t.Fatalf("invalid JSON array output %q: %v", outBuf.String(), err)
		}

		wantLen := n
		if limit >= 0 && int(limit) < wantLen {
			wantLen = int(limit)
		}
		if len(parsed) != wantLen {
			t.Fatalf("got %d items, want %d (n=%d, limit=%d)", len(parsed), wantLen, n, limit)
		}
		if transform == "id" {
			for i := range wantLen {
				if parsed[i] != items[i]["id"] {
					t.Fatalf("item %d = %#v, want %#v", i, parsed[i], items[i]["id"])
				}
			}
		}
	})
}

func TestCreateDownloadFileContainmentProp(t *testing.T) {
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	pdfHeader := []byte("%PDF-1.4\n")

	rapid.Check(t, func(t *rapid.T) {
		dir, err := os.MkdirTemp("", "download-prop-*")
		if err != nil {
			t.Fatalf("os.MkdirTemp: %v", err)
		}
		defer func() {
			_ = os.Chdir(origWD)
			_ = os.RemoveAll(dir)
		}()

		resolvedDir, err := filepath.EvalSymlinks(dir)
		if err != nil {
			t.Fatalf("EvalSymlinks: %v", err)
		}
		if err := os.Chdir(resolvedDir); err != nil {
			t.Fatalf("Chdir: %v", err)
		}

		dispName := rapid.OneOf(
			rapid.SampledFrom([]string{
				"", ".", "..", "/", "///", "\\", "\\\\",
				"../../../etc/passwd", `..\..\windows\system32\cmd.exe`,
				"a\x00b.pdf", "\x1b[31mevil.pdf", "a\x7fb.pdf", "report?.pdf",
				".pdf", "report.pdf",
				strings.Repeat("a", 300) + ".pdf",
			}),
			rapid.String(),
		).Draw(t, "dispName")

		headerVal := mime.FormatMediaType("attachment", map[string]string{"filename": dispName})
		if headerVal == "" {
			headerVal = `attachment; filename="` + strings.ReplaceAll(dispName, `"`, "") + `"`
		}
		resp := &http.Response{
			Header: http.Header{"Content-Disposition": []string{headerVal}},
		}

		f1, err := createDownloadFile(resp, pdfHeader)
		if err != nil {
			t.Fatalf("first createDownloadFile(%q) failed: %v", dispName, err)
		}
		f1Name := f1.Name()
		_ = f1.Close()

		f2, err := createDownloadFile(resp, pdfHeader)
		if err != nil {
			t.Fatalf("second createDownloadFile(%q) failed: %v", dispName, err)
		}
		f2Name := f2.Name()
		_ = f2.Close()

		if f1Name == f2Name {
			t.Fatalf("duplicate createDownloadFile(%q) reused path %q", dispName, f1Name)
		}
		for _, name := range []string{f1Name, f2Name} {
			abs, err := filepath.Abs(name)
			if err != nil {
				t.Fatalf("filepath.Abs(%q): %v", name, err)
			}
			resolvedFile, err := filepath.EvalSymlinks(abs)
			if err != nil {
				t.Fatalf("EvalSymlinks(%q): %v", abs, err)
			}
			if filepath.Dir(resolvedFile) != resolvedDir {
				t.Fatalf("created file %q escaped directory %q", resolvedFile, resolvedDir)
			}
			for _, r := range filepath.Base(resolvedFile) {
				if unicode.IsControl(r) {
					t.Fatalf("created filename %q contains control rune %U", resolvedFile, r)
				}
			}
		}
	})
}

func TestDisplayBaseURLNoLeakProp(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		scheme := rapid.SampledFrom([]string{"http", "https"}).Draw(t, "scheme")
		host := rapid.StringMatching(`[a-z0-9]{1,8}\.[a-z]{2,4}(:[0-9]{2,5})?`).Draw(t, "host")
		user := "usr_" + rapid.StringMatching(`[a-z0-9]{4,10}`).Draw(t, "user")
		pass := "pwd_" + rapid.StringMatching(`[a-z0-9]{6,12}`).Draw(t, "pass")
		pathSeg := "path_" + rapid.StringMatching(`[a-z0-9]{4,10}`).Draw(t, "path")
		queryVal := "tok_" + rapid.StringMatching(`[a-z0-9]{6,12}`).Draw(t, "query")
		frag := "frag_" + rapid.StringMatching(`[a-z0-9]{4,10}`).Draw(t, "frag")

		raw := (&url.URL{
			Scheme:   scheme,
			User:     url.UserPassword(user, pass),
			Host:     host,
			Path:     "/" + pathSeg,
			RawQuery: "token=" + queryVal,
			Fragment: frag,
		}).String()

		got := displayBaseURL(raw)
		want := scheme + "://" + host
		if got != want {
			t.Fatalf("displayBaseURL(%q) = %q, want %q", raw, got, want)
		}
		for _, secret := range []string{user, pass, pathSeg, queryVal, frag} {
			if strings.Contains(got, secret) {
				t.Fatalf("displayBaseURL(%q) leaked %q in %q", raw, secret, got)
			}
		}
	})

	rapid.Check(t, func(t *rapid.T) {
		raw := rapid.String().Draw(t, "raw")
		got := displayBaseURL(raw)
		if got == "" {
			return
		}
		parsed, err := url.Parse(got)
		if err != nil {
			t.Fatalf("displayBaseURL(%q) returned unparseable URL %q: %v", raw, got, err)
		}
		if parsed.Scheme == "" || parsed.Host == "" {
			t.Fatalf("displayBaseURL(%q) = %q missing scheme or host", raw, got)
		}
		if parsed.User != nil || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			t.Fatalf("displayBaseURL(%q) = %q retained user/path/query/fragment", raw, got)
		}
	})
}

func TestNestColonGroupsInvariantsProp(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		n := rapid.IntRange(1, 12).Draw(t, "groupCount")
		seen := make(map[string]bool, n)
		var groupNames []string
		for range n {
			depth := rapid.IntRange(1, 4).Draw(t, "depth")
			segs := make([]string, depth)
			for i := range depth {
				segs[i] = rapid.SampledFrom([]string{"a", "b", "c", "d", "e"}).Draw(t, "seg")
			}
			name := strings.Join(segs, ":")
			if !seen[name] {
				seen[name] = true
				groupNames = append(groupNames, name)
			}
		}

		perm := rapid.Permutation(groupNames).Draw(t, "perm")
		root := &cli.Command{Name: "mercury"}
		wantLeaves := make(map[string]string, len(perm))
		for i, name := range perm {
			leafName := "op-" + strconv.Itoa(i)
			marker := "marker-" + strconv.Itoa(i)
			root.Commands = append(root.Commands, &cli.Command{
				Name:     name,
				Category: "API RESOURCE",
				Commands: []*cli.Command{{Name: leafName, Usage: marker}},
			})
			wantLeaves[strings.ReplaceAll(name, ":", " ")+" "+leafName] = marker
		}

		nestColonGroups(root)

		var walk func(parent *cli.Command)
		walk = func(parent *cli.Command) {
			siblings := make(map[string]bool, len(parent.Commands))
			for _, child := range parent.Commands {
				if strings.Contains(child.Name, ":") {
					t.Fatalf("command %q still contains colon after nestColonGroups", child.Name)
				}
				if siblings[child.Name] {
					t.Fatalf("duplicate sibling %q under %q", child.Name, parent.Name)
				}
				siblings[child.Name] = true
				walk(child)
			}
		}
		walk(root)

		for path, wantMarker := range wantLeaves {
			cur := root
			for _, seg := range strings.Split(path, " ") {
				cur = cur.Command(seg)
				if cur == nil {
					t.Fatalf("leaf path %q missing segment %q after nestColonGroups", path, seg)
				}
			}
			if cur.Usage != wantMarker {
				t.Fatalf("leaf %q has Usage %q, want %q", path, cur.Usage, wantMarker)
			}
		}
	})
}

func TestEmbedFilesInvariantsProp(t *testing.T) {
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}
	emptyDir := t.TempDir()
	if err := os.Chdir(emptyDir); err != nil {
		t.Fatalf("os.Chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })

	rapid.Check(t, func(t *rapid.T) {
		tail := rapid.String().Draw(t, "tail")

		got, err := embedFiles(`\@`+tail, EmbedText, nil)
		if err != nil {
			t.Fatalf("embedFiles escaped @ failed: %v", err)
		}
		if got != "@"+tail {
			t.Fatalf("embedFiles(\\@%q) = %#v, want %q", tail, got, "@"+tail)
		}

		if !strings.HasPrefix(tail, "@") && !strings.HasPrefix(tail, `\@`) {
			plain, err := embedFiles(tail, EmbedText, nil)
			if err != nil {
				t.Fatalf("embedFiles plain %q failed: %v", tail, err)
			}
			if plain != tail {
				t.Fatalf("embedFiles plain %q = %#v", tail, plain)
			}
		}

		handle := rapid.StringMatching(`[a-zA-Z0-9_]{1,16}`).Draw(t, "handle")
		for _, style := range []FileEmbedStyle{EmbedText, EmbedIOReader} {
			gotHandle, err := embedFiles("@"+handle, style, nil)
			if err != nil {
				t.Fatalf("embedFiles(@%s, style=%v) failed: %v", handle, style, err)
			}
			if gotHandle != "@"+handle {
				t.Fatalf("embedFiles(@%s, style=%v) = %#v, want %q", handle, style, gotHandle, "@"+handle)
			}
		}

		missing := rapid.StringMatching(`[a-z0-9]{1,8}\.[a-z]{2,4}`).Draw(t, "missing")
		if _, err := embedFiles("@"+missing, EmbedText, nil); err == nil {
			t.Fatalf("embedFiles(@%s) succeeded for nonexistent file, want error", missing)
		}
	})
}

func TestToRevealedCardBoundsProp(t *testing.T) {
	t.Parallel()

	rapid.Check(t, func(t *rapid.T) {
		pan := rapid.OneOf(rapid.Just(""), rapid.StringMatching(`[0-9]{16}`)).Draw(t, "pan")
		cvv := rapid.OneOf(rapid.Just(""), rapid.StringMatching(`[0-9]{3,4}`)).Draw(t, "cvv")
		expMonth := rapid.OneOf(
			rapid.Custom(func(t *rapid.T) string {
				m := rapid.IntRange(-5, 20).Draw(t, "month")
				if rapid.Bool().Draw(t, "zeroPad") && m >= 0 && m < 10 {
					return "0" + strconv.Itoa(m)
				}
				return strconv.Itoa(m)
			}),
			rapid.StringMatching(`[a-zA-Z +-]{0,6}`),
		).Draw(t, "expMonth")
		expYear := rapid.OneOf(
			rapid.Custom(func(t *rapid.T) string {
				return strconv.Itoa(rapid.IntRange(-10, 2100).Draw(t, "year"))
			}),
			rapid.StringMatching(`[a-zA-Z +-]{0,6}`),
		).Draw(t, "expYear")

		d := lithicCardDetails{
			Pan:      pan,
			ExpMonth: expMonth,
			ExpYear:  expYear,
			Cvv:      cvv,
		}
		card, err := d.toRevealedCard()

		m, mErr := strconv.Atoi(strings.TrimSpace(expMonth))
		y, yErr := strconv.Atoi(strings.TrimSpace(expYear))
		wantOK := pan != "" && cvv != "" && mErr == nil && m >= 1 && m <= 12 && yErr == nil && y > 0

		if wantOK {
			if err != nil {
				t.Fatalf("toRevealedCard(%+v) failed: %v", d, err)
			}
			if card.CardNumber != pan || card.Cvc != cvv || card.Expiration.Month != m || card.Expiration.Year != y {
				t.Fatalf("toRevealedCard(%+v) = %+v, unexpected fields", d, card)
			}
		} else {
			if err == nil {
				t.Fatalf("toRevealedCard(%+v) succeeded with %+v, want error", d, card)
			}
		}
	})
}
