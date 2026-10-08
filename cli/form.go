package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/charmbracelet/huh"
	"github.com/spf13/cobra"
)

// FieldKind is a Field's value type — determines which huh.Field backs it
// and how its collected string value is converted for the request body.
type FieldKind int

const (
	FieldString FieldKind = iota
	FieldInt
	FieldFloat
	FieldBool
	FieldSelect
	// FieldSearch prompts for a query string, calls Field.Search, then
	// lets the user pick from the results — the CLI's equivalent of the
	// frontend's async-select fields (e.g. searching drugs/orderables when
	// creating an order instead of needing to already know the id).
	FieldSearch
)

// SearchOption is one result Field.Search returns — Label is shown in the
// picker, Value is what actually gets stored under Field.Key (typically an
// id).
type SearchOption struct {
	Label string
	Value string
}

// Field declares one value a form collects, once — the same declaration
// drives both an interactive huh prompt (for whatever wasn't already
// supplied via a flag) and a scripted/flag-driven run (nothing prompted at
// all when every field is preset). Key is the JSON body key the collected
// value ends up under.
type Field struct {
	Key         string
	Title       string
	Description string
	Kind        FieldKind
	Required    bool
	// Options is used only when Kind == FieldSelect.
	Options []huh.Option[string]
	// Search is used only when Kind == FieldSearch — called with whatever
	// the user typed, plus every other field's value collected so far
	// (same shape as ShowIf's values), so e.g. an encounter search can
	// scope itself to a patient_id an earlier field already resolved.
	// Returning zero results is treated as an error (not a silently-empty
	// picker), since nothing to select from this field is not a valid
	// resolution.
	Search func(query string, values map[string]string) ([]SearchOption, error)
	// ShowIf gates a conditional field (e.g. drug-order fields, only when
	// is_drug_order was confirmed) against every other field's value
	// collected so far in this run, keyed by Field.Key — bool fields show
	// up as "true"/"false". Evaluated live as the user progresses through
	// the form (huh.Group.WithHideFunc) for every kind except FieldSearch,
	// which resolves immediately when reached (see RunForm) — nil means
	// always shown.
	ShowIf func(values map[string]string) bool
}

// RunForm prompts interactively for any field not already present in
// preset (i.e. a flag the caller already passed) and returns a plain
// map[string]any ready to pass straight to APIClient.Do as the request
// body — the same flags-first, prompt-what's-missing pattern
// cli/extension/init.go already uses, just generalized into one reusable
// helper instead of a one-off per command. Required string/int/float
// fields get a non-empty validator; FieldInt/FieldFloat values are parsed
// before being placed in the returned map (so the body serializes as a
// JSON number, not a string).
//
// Non-search fields accumulate into one combined huh.Form (one group per
// field, so each can carry its own WithHideFunc) and run together as a
// single smooth multi-step session. A FieldSearch field breaks that
// grouping: whatever accumulated so far runs first, then the search's own
// two-step query→pick prompt runs on its own (it needs a real network call
// in between the two steps, which a single static huh.Form can't do),
// then accumulation resumes for whatever follows it.
func RunForm(fields []Field, preset map[string]any) (map[string]any, error) {
	values := map[string]any{}
	for k, v := range preset {
		values[k] = v
	}

	// Bound before building any huh.Field/Group, so a later field's
	// ShowIf/HideFunc closure can read an earlier field's live answer by
	// the time huh actually evaluates it — all these pointers already
	// exist by then, regardless of declaration order.
	strs := map[string]*string{}
	bools := map[string]*bool{}

	liveValues := func() map[string]string {
		m := map[string]string{}
		for k, v := range values {
			m[k] = fmt.Sprintf("%v", v)
		}
		for k, p := range strs {
			m[k] = *p
		}
		for k, p := range bools {
			m[k] = strconv.FormatBool(*p)
		}
		return m
	}

	var groups []*huh.Group
	var toParse []Field // FieldInt/FieldFloat fields actually prompted, needing parsing after Run

	flush := func() error {
		if len(groups) == 0 {
			return nil
		}
		if err := huh.NewForm(groups...).Run(); err != nil {
			return fmt.Errorf("cli: form: %w", err)
		}
		groups = nil
		return nil
	}

	for _, f := range fields {
		if _, ok := values[f.Key]; ok {
			continue // already set via preset/flag
		}
		f := f // capture for the HideFunc/Search closures below

		if f.ShowIf != nil && !f.ShowIf(liveValues()) {
			continue
		}

		if f.Kind == FieldSearch {
			if err := flush(); err != nil {
				return nil, err
			}
			query := new(string)
			if err := huh.NewForm(huh.NewGroup(
				huh.NewInput().Title(f.Title).Description(f.Description).Value(query),
			)).Run(); err != nil {
				return nil, fmt.Errorf("cli: form: %w", err)
			}
			opts, err := f.Search(*query, liveValues())
			if err != nil {
				return nil, fmt.Errorf("cli: form: search %s: %w", f.Key, err)
			}
			if len(opts) == 0 {
				return nil, fmt.Errorf("cli: form: no matches for %s %q", f.Key, *query)
			}
			huhOpts := make([]huh.Option[string], len(opts))
			for i, o := range opts {
				huhOpts[i] = huh.NewOption(o.Label, o.Value)
			}
			picked := new(string)
			if err := huh.NewForm(huh.NewGroup(
				huh.NewSelect[string]().Title("Select " + f.Title).Options(huhOpts...).Value(picked),
			)).Run(); err != nil {
				return nil, fmt.Errorf("cli: form: %w", err)
			}
			values[f.Key] = *picked
			continue
		}

		var field huh.Field
		switch f.Kind {
		case FieldBool:
			b := new(bool)
			bools[f.Key] = b
			field = huh.NewConfirm().Title(f.Title).Description(f.Description).Value(b)
		case FieldSelect:
			s := new(string)
			strs[f.Key] = s
			field = huh.NewSelect[string]().Title(f.Title).Description(f.Description).Options(f.Options...).Value(s)
		default: // FieldString, FieldInt, FieldFloat — huh.Input is always string-backed
			s := new(string)
			strs[f.Key] = s
			input := huh.NewInput().Title(f.Title).Description(f.Description).Value(s)
			if f.Required {
				input = input.Validate(huh.ValidateNotEmpty())
			}
			field = input
			if f.Kind != FieldString {
				toParse = append(toParse, f)
			}
		}

		group := huh.NewGroup(field)
		if f.ShowIf != nil {
			group = group.WithHideFunc(func() bool { return !f.ShowIf(liveValues()) })
		}
		groups = append(groups, group)
	}

	if err := flush(); err != nil {
		return nil, err
	}

	for k, p := range strs {
		values[k] = *p
	}
	for k, p := range bools {
		values[k] = *p
	}
	for _, f := range toParse {
		raw, _ := values[f.Key].(string)
		if raw == "" {
			delete(values, f.Key) // an optional numeric field left blank — omit, don't send "0"
			continue
		}
		switch f.Kind {
		case FieldInt:
			n, err := strconv.Atoi(raw)
			if err != nil {
				return nil, fmt.Errorf("cli: form: %s must be an integer: %w", f.Key, err)
			}
			values[f.Key] = n
		case FieldFloat:
			n, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return nil, fmt.Errorf("cli: form: %s must be a number: %w", f.Key, err)
			}
			values[f.Key] = n
		}
	}

	// Drop any field a HideFunc kept hidden for the whole run — it was
	// never shown to huh, so its zero-value pointer would otherwise leak
	// into the body as "" / false / 0.
	shown := map[string]bool{}
	for _, f := range fields {
		if _, ok := values[f.Key]; !ok {
			continue
		}
		if f.ShowIf != nil && !f.ShowIf(liveValues()) {
			continue
		}
		shown[f.Key] = true
	}
	for k := range values {
		if !shown[k] {
			if _, wasPreset := preset[k]; !wasPreset {
				delete(values, k)
			}
		}
	}

	// An optional field resolving to an empty string — whether typed blank
	// at a prompt or passed as e.g. --drug-id "" to mean "none" — must not
	// survive as a literal "" in the body: many such fields bind into a
	// *string on the server (e.g. a uuid column), and an empty string is
	// not a valid uuid, so it'd fail server-side instead of just being
	// omitted the way a true absence would be.
	fieldByKey := map[string]Field{}
	for _, f := range fields {
		fieldByKey[f.Key] = f
	}
	for k, v := range values {
		if s, ok := v.(string); ok && s == "" && !fieldByKey[k].Required {
			delete(values, k)
		}
	}

	return values, nil
}

// SearchAPI builds a Field.Search function backed by a GET list endpoint —
// the CLI's equivalent of a frontend async-select's search helper (e.g.
// lib/forms/inventory/drug-search.ts). path is the list route (e.g.
// "/inventory/drugs"), queryParam is the server's own search query param
// name (almost always "query"), and label extracts the display string for
// each result row from the raw decoded JSON (so callers never need a
// typed model — consistent with every other CLI command in this repo,
// which only ever builds/reads plain maps).
func SearchAPI(client *APIClient, ctx context.Context, path, queryParam string, label func(row map[string]any) string) func(query string, values map[string]string) ([]SearchOption, error) {
	return func(q string, _ map[string]string) ([]SearchOption, error) {
		v := url.Values{}
		v.Set(queryParam, q)
		v.Set("per_page", "10")
		resp, err := client.Do(http.MethodGet, WithQuery(path, v), nil, ctx)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var page struct {
			Data []map[string]any `json:"data"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&page); err != nil {
			return nil, fmt.Errorf("cli: search %s: decode response: %w", path, err)
		}
		opts := make([]SearchOption, 0, len(page.Data))
		for _, row := range page.Data {
			opts = append(opts, SearchOption{Label: label(row), Value: fmt.Sprintf("%v", row["id"])})
		}
		return opts, nil
	}
}

// FlagsProvided reports whether any of names was explicitly passed on the
// command line — mirrors extension init's own flagsProvided check, used to
// decide whether a command should go straight to the request (all flags
// given) or fall back to RunForm for whatever's missing.
func FlagsProvided(cmd *cobra.Command, names ...string) bool {
	for _, n := range names {
		if cmd.Flags().Changed(n) {
			return true
		}
	}
	return false
}
