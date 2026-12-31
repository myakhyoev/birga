package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"

	"gitlab.com/loyihalar/birga/backend/internal/domain"
)

const (
	filePerm = 0o600

	keyMinAge     = "min_age"
	keyMaxAge     = "max_age"
	keyMinutes    = "minutes"
	keyDifficulty = "difficulty"
	keyGoal       = "goal_en"

	// secondText marks a field under which the page has two texts (see read-content.js).
	secondText = "[second text in this field]"
	// idFormat continues the ids of migration 000030.
	idFormat = "a7abb000-0000-4000-8000-%012d"
)

// textKeys are the text columns of activities, named alike on the page and in the table.
var textKeys = []string{
	"title_uz", "title_ru", "title_en", "main_idea_uz", "main_idea_ru", "main_idea_en",
	"description_uz", "description_ru", "description_en", "easier_uz", "easier_ru", "easier_en",
	"harder_uz", "harder_ru", "harder_en",
}

// fieldKeys are all fields in the order they are hashed; the same list is in read-content.js.
var fieldKeys = append(append([]string{keyMinAge, keyMaxAge, keyMinutes, keyDifficulty}, textKeys...),
	"goal_uz", "goal_ru", keyGoal)

var difficulties = map[string]string{
	"Oson":     domain.DifficultyEasy,
	"Odatdagi": domain.DifficultyNormal,
	"Oʻrtacha": domain.DifficultyNormal,
	"Qiyin":    domain.DifficultyDifficult,
}

// version is one activity: one age version inside a day block of the page.
type version struct {
	FigmaID string            `json:"figma_id"`
	ID      string            `json:"id,omitempty"`
	Block   string            `json:"block,omitempty"`
	Version string            `json:"version,omitempty"`
	Hash    string            `json:"hash"`
	Extra   []string          `json:"extra,omitempty"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func (v version) label() string { return fmt.Sprintf("%s, %s (%s)", v.Block, v.Version, v.FigmaID) }

func (v version) draft() bool { return strings.Contains(strings.ToLower(v.Block+v.Version), "draft") }

type block struct {
	FigmaID string `json:"figma_id"`
	Name    string `json:"name"`
	Hash    string `json:"hash"`
}

// export is what read-content.js returned.
type export struct {
	Activities []version `json:"activities"`
	Others     []block   `json:"others"`
}

// snapshot is what has been imported.
type snapshot struct {
	Activities []version `json:"activities"`
	Others     []block   `json:"others"`
}

// result is what an import does, and what it had to leave out.
type result struct {
	snap     snapshot
	added    []version
	edited   []edit
	goals    map[string]string
	problems []string
	notes    []string
}

type edit struct{ before, after version }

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
func hashFields(fields map[string]string) string {
	values := make([]string, len(fieldKeys))
	for i, k := range fieldKeys {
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
	known, onPage := map[string]version{}, map[string]bool{}
	for _, v := range snap.Activities {
		known[v.FigmaID] = v
	}

	var b strings.Builder

	same := 0

	for _, v := range page.Activities {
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

	for _, v := range snap.Activities {
		if !onPage[v.FigmaID] {
			fmt.Fprintf(&b, "GONE     %s (%s), still in the app\n", v.Fields["title_en"], v.FigmaID)
		}
	}

	seen := map[string]string{}
	for _, o := range snap.Others {
		seen[o.FigmaID] = o.Hash
	}

	for _, o := range page.Others {
		if hash, ok := seen[o.FigmaID]; !ok {
			fmt.Fprintf(&b, "OTHER    %s (%s) is new, not an activity\n", o.Name, o.FigmaID)
		} else if hash != o.Hash {
			fmt.Fprintf(&b, "OTHER    %s (%s) was edited, not an activity\n", o.Name, o.FigmaID)
		}
	}

	fmt.Fprintf(&b, "%d activities unchanged\n", same)

	return b.String()
}

// plan checks the exported activities and sorts them into additions and edits. An activity with a
// problem is left out, so it shows up again in the next check.
func plan(snap snapshot, page export, goals map[string]string) result {
	res := result{snap: snap, goals: goals}
	res.snap.Activities = append([]version(nil), snap.Activities...)

	for _, v := range page.Activities {
		if v.draft() {
			res.notes = append(res.notes, v.label()+": marked as a draft, skipped")

			continue
		}

		at := -1

		for i, s := range res.snap.Activities {
			if s.FigmaID == v.FigmaID {
				at = i
			}
		}

		if at >= 0 && res.snap.Activities[at].Hash == v.Hash {
			continue
		}

		if problems := validate(v, res.snap.Activities, goals); len(problems) > 0 {
			for _, p := range problems {
				res.problems = append(res.problems, v.label()+": "+p)
			}

			continue
		}

		if note := v.Fields["note"]; note != "" {
			res.notes = append(res.notes, v.label()+": "+note)
		}

		stored := version{FigmaID: v.FigmaID, Hash: v.Hash, Fields: map[string]string{}}
		for _, k := range fieldKeys {
			stored.Fields[k] = v.Fields[k]
		}

		if at < 0 {
			stored.ID = nextID(res.snap.Activities)
			res.added = append(res.added, stored)
			res.snap.Activities = append(res.snap.Activities, stored)

			continue
		}

		stored.ID = res.snap.Activities[at].ID
		res.edited = append(res.edited, edit{before: res.snap.Activities[at], after: stored})
		res.snap.Activities[at] = stored
	}

	return res
}

func nextID(imported []version) string {
	last := 0

	for _, v := range imported {
		if n, err := strconv.Atoi(v.ID[strings.LastIndex(v.ID, "-")+1:]); err == nil && n > last {
			last = n
		}
	}

	return fmt.Sprintf(idFormat, last+1)
}

// validate returns what keeps an activity from going into the app.
func validate(v version, imported []version, goals map[string]string) []string {
	if hashFields(v.Fields) != v.Hash {
		return []string{"the copied text differs from Figma (hash mismatch); export it again"}
	}

	var problems []string

	for _, k := range fieldKeys {
		value := v.Fields[k]

		switch {
		case value == "":
			problems = append(problems, k+" is empty")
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

	if v.Fields[keyDifficulty] != "" && difficulties[v.Fields[keyDifficulty]] == "" {
		problems = append(problems, fmt.Sprintf("unknown difficulty %q", v.Fields[keyDifficulty]))
	}

	if g := v.Fields[keyGoal]; g != "" && goals[g] == "" {
		problems = append(problems, fmt.Sprintf("goal %q has no matching goal in the app (seeds/figma/goals.json)", g))
	}

	problems = append(problems, validateNumbers(v)...)

	for _, other := range imported {
		if other.FigmaID == v.FigmaID {
			continue
		}

		for _, k := range []string{"title_uz", "title_ru", "title_en", "description_uz", "description_ru", "description_en"} {
			if v.Fields[k] != "" && v.Fields[k] == other.Fields[k] {
				problems = append(problems, fmt.Sprintf("%s is the same as in %q", k, other.Fields["title_en"]))
			}
		}
	}

	return problems
}

func validateNumbers(v version) []string {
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
		fmt.Fprintf(&b, "ADD      %s: %s, ages %s-%s\n", v.ID, v.Fields["title_en"], v.Fields[keyMinAge], v.Fields[keyMaxAge])
	}

	for _, e := range r.edited {
		fmt.Fprintf(&b, "EDIT     %s: %s (%s)\n", e.after.ID, e.after.Fields["title_en"], strings.Join(changedKeys(e), ", "))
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

	for _, k := range fieldKeys {
		if e.before.Fields[k] != e.after.Fields[k] {
			keys = append(keys, k)
		}
	}

	return keys
}
