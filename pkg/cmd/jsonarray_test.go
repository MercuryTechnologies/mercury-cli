package cmd

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShowJSONIteratorExplicitJSON(t *testing.T) {
	t.Parallel()

	capture := func(t *testing.T, items []map[string]any, opts ShowJSONOpts, itemsToDisplay int64) string {
		t.Helper()
		r, w, err := os.Pipe()
		require.NoError(t, err)
		defer r.Close()

		opts.Stderr = io.Discard
		opts.Stdout = w
		err = ShowJSONIterator(&sliceIterator[map[string]any]{items: items}, itemsToDisplay, opts)
		w.Close()
		require.NoError(t, err)

		var buf bytes.Buffer
		_, _ = buf.ReadFrom(r)
		return buf.String()
	}
	two := []map[string]any{{"id": "abc", "name": "first"}, {"id": "def", "name": "second"}}

	t.Run("prints one parseable array", func(t *testing.T) {
		t.Parallel()
		out := capture(t, two, ShowJSONOpts{ExplicitFormat: true, Format: "json"}, -1)
		var parsed []map[string]any
		require.NoError(t, json.Unmarshal([]byte(out), &parsed))
		assert.Equal(t, []map[string]any{{"id": "abc", "name": "first"}, {"id": "def", "name": "second"}}, parsed)
	})

	t.Run("applies the transform to each item", func(t *testing.T) {
		t.Parallel()
		out := capture(t, two, ShowJSONOpts{ExplicitFormat: true, Format: "json", Transform: "id"}, -1)
		var parsed []string
		require.NoError(t, json.Unmarshal([]byte(out), &parsed))
		assert.Equal(t, []string{"abc", "def"}, parsed)
	})

	t.Run("respects the item limit", func(t *testing.T) {
		t.Parallel()
		out := capture(t, two, ShowJSONOpts{ExplicitFormat: true, Format: "json"}, 1)
		var parsed []map[string]any
		require.NoError(t, json.Unmarshal([]byte(out), &parsed))
		assert.Len(t, parsed, 1)
	})

	t.Run("prints an empty array for an empty list", func(t *testing.T) {
		t.Parallel()
		out := capture(t, nil, ShowJSONOpts{ExplicitFormat: true, Format: "json"}, -1)
		assert.JSONEq(t, `[]`, out)
	})

	t.Run("raw output keeps one value per line", func(t *testing.T) {
		t.Parallel()
		out := capture(t, two, ShowJSONOpts{ExplicitFormat: true, Format: "json", Transform: "id", RawOutput: true}, -1)
		assert.Equal(t, "abc\ndef\n", out)
	})

	t.Run("the default format still streams", func(t *testing.T) {
		t.Parallel()
		out := capture(t, two, ShowJSONOpts{Format: "json"}, -1)
		assert.Error(t, json.Unmarshal([]byte(out), new(any)))
	})
}
