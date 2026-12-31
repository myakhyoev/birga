package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"gitlab.com/loyihalar/birga/backend/internal/domain"
)

const (
	filePerm = 0o600

	keyMinAge     = "min_age"
	keyMaxAge     = "max_age"
	keyMinutes    = "minutes"
	keyDifficulty = "difficulty"
	keyGoal       = "goal_en"
	keyTitle      = "title"
	keyLink       = "link"

	// secondText marks a field under which the page has two texts (see read-content.js).
	secondText = "[second text in this field]"
)

// Kinds of items on the page.
const (
	kindActivity = "activity"
	kindTip      = "tip"
	kindRead     = "read"
)

// kindSpec says how a kind is hashed, checked and stored.
type kindSpec struct {
	table string
	// idFormat numbers the rows; that of activities continues migration 000030.
	idFormat string
	// keys are the fields in the order they are hashed; the same lists are in read-content.js.
	keys []string
	// optional fields may be empty and are not stored in the table.
	optional []string
	// unique fields must differ from those of every other item, or the item is an unedited copy.
	unique []string
}

var kinds = map[string]kindSpec{
	kindActivity: {
		table:    "activities",
		idFormat: "a7abb000-0000-4000-8000-%012d",
		keys: append([]string{keyMinAge, keyMaxAge, keyMinutes, keyDifficulty},
			inLanguages(keyTitle, "main_idea", "description", "easier", "harder", "goal")...),
		unique: inLanguages(keyTitle, "description"),
	},
	kindTip: {
		table:    "tips",
		idFormat: "a7abb100-0000-4000-8000-%012d",
		keys:     append([]string{"source", keyLink}, inLanguages("text")...),
		optional: []string{"source", keyLink},
		unique:   inLanguages("text"),
	},
	kindRead: {
		table:    "articles",
		idFormat: "a7abb200-0000-4000-8000-%012d",
		keys:     append([]string{"access", keyLink}, inLanguages(keyTitle, "body", "linked_word")...),
		optional: append([]string{"access", keyLink}, inLanguages("linked_word")...),
		unique:   inLanguages(keyTitle, "body"),
	},
}

func inLanguages(names ...string) []string {
	var keys []string
	for _, n := range names {
		keys = append(keys, n+"_uz", n+"_ru", n+"_en")
	}

	return keys
}

// tag is where a tip or read goes in the app. The page does not say it, so whoever runs the import
// decides (seeds/figma/tags.json, by Figma id).
type tag struct {
	Goal  string `json:"goal,omitempty"`  // goals.name_en, reads only
	Topic string `json:"topic,omitempty"` // topics.name_en
}

// lookup holds the names the page's items are matched to.
type lookup struct {
	goals map[string]string // goal on the page -> goals.name_en
	tags  map[string]tag
}

var difficulties = map[string]string{
	"Oson":     domain.DifficultyEasy,
	"Odatdagi": domain.DifficultyNormal,
	"Oʻrtacha": domain.DifficultyNormal,
	"Qiyin":    domain.DifficultyDifficult,
}

// item is one activity (one age version of a day block), tip or short read.
type item struct {
	FigmaID string            `json:"figma_id"`
	Kind    string            `json:"kind"`
	ID      string            `json:"id,omitempty"`
	Block   string            `json:"block,omitempty"`
	Version string            `json:"version,omitempty"`
	Hash    string            `json:"hash"`
	Extra   []string          `json:"extra,omitempty"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func (v item) label() string { return fmt.Sprintf("%s, %s (%s)", v.Block, v.Version, v.FigmaID) }

func (v item) draft() bool { return strings.Contains(strings.ToLower(v.Block+v.Version), "draft") }

// name is a short name of the item for reports.
func (v item) name() string {
	if t := v.Fields["title_en"]; t != "" {
		return oneLine(t)
	}

	const maxLength = 60

	text := []rune(oneLine(v.Fields["text_en"]))

	return string(text[:min(len(text), maxLength)])
}

type block struct {
	FigmaID string `json:"figma_id"`
	Name    string `json:"name"`
	Hash    string `json:"hash"`
}

// export is what read-content.js returned.
type export struct {
	Items  []item  `json:"items"`
	Others []block `json:"others"`
}

// snapshot is what has been imported.
type snapshot struct {
	Items  []item  `json:"items"`
	Others []block `json:"others"`
}

// result is what an import does, and what it had to leave out.
type result struct {
	snap     snapshot
	added    []item
	edited   []edit
	names    lookup
	problems []string
	notes    []string
}

type edit struct{ before, after item }

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path) //nolint:gosec // a developer tool, the path is its argument
	if err != nil {
		return err
	}

	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}

	return nil
}

func writeJSON(path string, v any) error {
	var buf bytes.Buffer

	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")

	if err := enc.Encode(v); err != nil {
		return err
	}

	return os.WriteFile(path, buf.Bytes(), filePerm)
}

// hashFields is the hash of read-content.js: two 32-bit FNV-1a runs over the UTF-16 units.
func hashFields(kind string, fields map[string]string) string {
	keys := kinds[kind].keys
	values := make([]string, len(keys))

	for i, k := range keys {
		values[i] = fields[k]
	}

	units := utf16.Encode([]rune(strings.Join(values, "\x1f")))
	out := ""

	for _, h := range []uint32{0x811c9dc5, 0x9747b28c} {
		for _, u := range units {
			h = (h ^ uint32(u)) * 16777619 //nolint:mnd // the FNV prime
		}

		out += fmt.Sprintf("%08x", h)
	}

	return out
}

// compare reports what differs between the page and the snapshot.
func compare(snap snapshot, page export) string {
	known, onPage := map[string]item{}, map[string]bool{}
	for _, v := range snap.Items {
		known[v.FigmaID] = v
	}

	var b strings.Builder

	same := 0

	for _, v := range page.Items {
		onPage[v.FigmaID] = true
		old, ok := known[v.FigmaID]

		switch {
		case ok && old.Hash == v.Hash:
			same++
		case v.draft():
			fmt.Fprintf(&b, "DRAFT    %s\n", v.label())
		case ok:
			fmt.Fprintf(&b, "EDITED   %s\n", v.label())
		default:
			fmt.Fprintf(&b, "NEW      %s\n", v.label())
		}
	}

	for _, v := range snap.Items {
		if !onPage[v.FigmaID] {
			fmt.Fprintf(&b, "GONE     %s (%s), still in the app\n", v.name(), v.FigmaID)
		}
	}

	seen := map[string]string{}
	for _, o := range snap.Others {
		seen[o.FigmaID] = o.Hash
	}

	for _, o := range page.Others {
		if hash, ok := seen[o.FigmaID]; !ok {
			fmt.Fprintf(&b, "OTHER    %s (%s) is new, not imported\n", o.Name, o.FigmaID)
		} else if hash != o.Hash {
			fmt.Fprintf(&b, "OTHER    %s (%s) was edited, not imported\n", o.Name, o.FigmaID)
		}
	}

	fmt.Fprintf(&b, "%d items unchanged\n", same)

	return b.String()
}

// plan checks the exported items and sorts them into additions and edits. An item with a
// problem is left out, so it shows up again in the next check.
func plan(snap snapshot, page export, names lookup) result {
	res := result{snap: snap, names: names}
	res.snap.Items = append([]item(nil), snap.Items...)

	for _, v := range page.Items {
		if v.draft() {
			res.notes = append(res.notes, v.label()+": marked as a draft, skipped")

			continue
		}

		at := -1

		for i, s := range res.snap.Items {
			if s.FigmaID == v.FigmaID {
				at = i
			}
		}

		if at >= 0 && res.snap.Items[at].Hash == v.Hash {
			continue
		}

		if problems := validate(v, res.snap.Items, names); len(problems) > 0 {
			for _, p := range problems {
				res.problems = append(res.problems, v.label()+": "+p)
			}

			continue
		}

		if note := v.Fields["note"]; note != "" {
			res.notes = append(res.notes, v.label()+": "+note)
		}

		stored := item{FigmaID: v.FigmaID, Kind: v.Kind, Hash: v.Hash, Fields: map[string]string{}}
		for _, k := range kinds[v.Kind].keys {
			stored.Fields[k] = v.Fields[k]
		}

		if at < 0 {
			stored.ID = nextID(v.Kind, res.snap.Items)
			res.added = append(res.added, stored)
			res.snap.Items = append(res.snap.Items, stored)

			continue
		}

		stored.ID = res.snap.Items[at].ID
		res.edited = append(res.edited, edit{before: res.snap.Items[at], after: stored})
		res.snap.Items[at] = stored
	}

	return res
}

func nextID(kind string, imported []item) string {
	last := 0

	for _, v := range imported {
		if n, err := strconv.Atoi(v.ID[strings.LastIndex(v.ID, "-")+1:]); err == nil && v.Kind == kind && n > last {
			last = n
		}
	}

	return fmt.Sprintf(kinds[kind].idFormat, last+1)
}

// validate returns what keeps an item from going into the app.
func validate(v item, imported []item, names lookup) []string {
	spec, ok := kinds[v.Kind]
	if !ok {
		return []string{fmt.Sprintf("unknown kind %q", v.Kind)}
	}

	if hashFields(v.Kind, v.Fields) != v.Hash {
		return []string{"the copied text differs from Figma (hash mismatch); export it again"}
	}

	var problems []string

	for _, k := range spec.keys {
		value := v.Fields[k]

		switch {
		case value == "":
			if !slices.Contains(spec.optional, k) {
				problems = append(problems, k+" is empty")
			}
		case strings.Contains(value, secondText):
			problems = append(problems, k+" holds two texts")
		case strings.HasSuffix(k, "_ru") && !hasCyrillic(value):
			problems = append(problems, k+" is not in Russian")
		case (strings.HasSuffix(k, "_uz") || strings.HasSuffix(k, "_en")) && hasCyrillic(value):
			problems = append(problems, k+" has Cyrillic letters")
		}
	}

	if len(v.Extra) > 0 {
		problems = append(problems, fmt.Sprintf("texts outside any known field: %q", v.Extra))
	}

	switch v.Kind {
	case kindActivity:
		problems = append(problems, validateActivity(v, names.goals)...)
	case kindTip:
		problems = append(problems, validateTip(v, names.tags[v.FigmaID])...)
	case kindRead:
		if names.tags[v.FigmaID].Goal == "" {
			problems = append(problems, "no goal chosen in seeds/figma/tags.json")
		}
	}

	return append(problems, validateUnique(v, imported, spec.unique)...)
}

func validateUnique(v item, imported []item, keys []string) []string {
	var problems []string

	for _, other := range imported {
		if other.FigmaID == v.FigmaID || other.Kind != v.Kind {
			continue
		}

		for _, k := range keys {
			if v.Fields[k] != "" && v.Fields[k] == other.Fields[k] {
				problems = append(problems, fmt.Sprintf("%s is the same as in %q", k, other.name()))
			}
		}
	}

	return problems
}

func validateActivity(v item, goals map[string]string) []string {
	var problems []string

	if d := v.Fields[keyDifficulty]; d != "" && difficulties[d] == "" {
		problems = append(problems, fmt.Sprintf("unknown difficulty %q", d))
	}

	if g := v.Fields[keyGoal]; g != "" && goals[g] == "" {
		problems = append(problems, fmt.Sprintf("goal %q has no matching goal in the app (seeds/figma/goals.json)", g))
	}

	return append(problems, validateNumbers(v)...)
}

func validateTip(v item, t tag) []string {
	var problems []string

	if t.Topic == "" {
		problems = append(problems, "no topic chosen in seeds/figma/tags.json")
	}

	for _, k := range inLanguages("text") {
		if n := utf8.RuneCountInString(v.Fields[k]); n > domain.MaxTipTextLength {
			problems = append(problems, fmt.Sprintf("%s has %d characters, at most %d fit", k, n, domain.MaxTipTextLength))
		}
	}

	return problems
}

func validateNumbers(v item) []string {
	var problems []string

	number := func(key string) int {
		n, err := strconv.Atoi(v.Fields[key])
		if err != nil && v.Fields[key] != "" {
			problems = append(problems, fmt.Sprintf("%s is not a number: %q", key, v.Fields[key]))
		}

		return n
	}

	minAge, maxAge, minutes := number(keyMinAge), number(keyMaxAge), number(keyMinutes)
	if len(problems) > 0 {
		return problems
	}

	if minAge < domain.MinChildAge || maxAge > domain.MaxActivityAge || minAge > maxAge {
		problems = append(problems, fmt.Sprintf("ages %d-%d are outside %d-%d",
			minAge, maxAge, domain.MinChildAge, domain.MaxActivityAge))
	}

	if minutes < 1 || minutes > domain.MaxActivityDurationMinutes {
		problems = append(problems, fmt.Sprintf("%d minutes is outside 1-%d", minutes, domain.MaxActivityDurationMinutes))
	}

	return problems
}

func hasCyrillic(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return unicode.Is(unicode.Cyrillic, r) })
}

func (r result) report() string {
	var b strings.Builder

	for _, v := range r.added {
		fmt.Fprintf(&b, "ADD      %s %s: %s\n", v.Kind, v.ID, v.name())
	}

	for _, e := range r.edited {
		fmt.Fprintf(&b, "EDIT     %s %s: %s (%s)\n", e.after.Kind, e.after.ID, e.after.name(), strings.Join(changedKeys(e), ", "))
	}

	for _, p := range r.problems {
		fmt.Fprintf(&b, "PROBLEM  %s\n", p)
	}

	for _, n := range r.notes {
		fmt.Fprintf(&b, "NOTE     %s\n", n)
	}

	return b.String()
}

func changedKeys(e edit) []string {
	var keys []string

	for _, k := range kinds[e.after.Kind].keys {
		if e.before.Fields[k] != e.after.Fields[k] {
			keys = append(keys, k)
		}
	}

	return keys
}
