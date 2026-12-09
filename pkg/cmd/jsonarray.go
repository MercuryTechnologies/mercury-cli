package cmd

import (
	"encoding/json"
	"strings"

	"github.com/MercuryTechnologies/mercury-cli/internal/jsonview"
	"github.com/tidwall/gjson"
)

// showsJSONArray reports whether a list command prints its items as one JSON array.
// An explicit --format json promises a JSON document, so a parser must be able to read the
// whole output. Without --format, list output stays a stream for people and jq, jsonl stays
// one object per line, and --raw-output keeps printing one transformed value per line.
func showsJSONArray(opts ShowJSONOpts) bool {
	return opts.ExplicitFormat && strings.EqualFold(opts.Format, "json") && !opts.RawOutput
}

// showJSONArray prints up to itemsToDisplay items (-1 for no limit) as one JSON array,
// applying --transform to each item as the streaming output does. An empty list prints [].
func showJSONArray[T any](iter jsonview.Iterator[T], itemsToDisplay int64, opts ShowJSONOpts) error {
	items := []json.RawMessage{}
	for itemsToDisplay != 0 && iter.Next() {
		obj, err := itemJSON(iter.Current())
		if err != nil {
			return err
		}
		if opts.Transform != "" {
			if transformed := obj.Get(opts.Transform); transformed.Exists() {
				obj = transformed
			}
		}
		items = append(items, json.RawMessage(obj.Raw))
		itemsToDisplay--
	}
	if err := iter.Err(); err != nil {
		return err
	}

	array, err := json.Marshal(items)
	if err != nil {
		return err
	}
	arrayOpts := opts
	arrayOpts.Transform = ""
	out, err := formatJSON(gjson.ParseBytes(array), arrayOpts)
	if err != nil {
		return err
	}
	_, err = opts.Stdout.Write(out)
	return err
}

func itemJSON(item any) (gjson.Result, error) {
	if hasRaw, ok := item.(hasRawJSON); ok {
		return gjson.Parse(hasRaw.RawJSON()), nil
	}
	data, err := json.Marshal(item)
	if err != nil {
		return gjson.Result{}, err
	}
	return gjson.ParseBytes(data), nil
}
