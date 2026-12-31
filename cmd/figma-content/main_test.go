package main

import (
	"context"
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

var testGoals = map[string]string{"Understanding feelings": "Emotions"}

func loadSnapshot(t *testing.T) snapshot {
	t.Helper()

	var s snapshot
	if err := readJSON("../../"+snapshotPath, &s); err != nil {
		t.Fatal(err)
	}

	return s
}

// variant copies an imported activity under a new Figma id with other texts.
func variant(v version, figmaID string, change map[string]string) version {
	out := version{FigmaID: figmaID, Block: "Day 8 · A50", Version: "Ages 2-3", Fields: maps.Clone(v.Fields)}

	for _, k := range textKeys {
		if strings.HasSuffix(k, "_ru") {
			out.Fields[k] = "Новое " + figmaID + ": it's " + k
		} else {
			out.Fields[k] = "New " + figmaID + ": it's " + k
		}
	}

	maps.Copy(out.Fields, change)
	out.Hash = hashFields(out.Fields)

	return out
}

func TestSnapshotHashes(t *testing.T) {
	for _, v := range loadSnapshot(t).Activities {
		if got := hashFields(v.Fields); got != v.Hash {
			t.Errorf("%s: hash %s, want %s", v.FigmaID, got, v.Hash)
		}
	}
}

func TestPlan_Problems(t *testing.T) {
	snap := loadSnapshot(t)
	first := snap.Activities[0]

	broken := variant(first, "9:1", nil)
	broken.Fields["title_en"] = "changed on the way"

	cases := map[string]struct {
		v    version
		want string
	}{
		"copy differs":  {broken, "hash mismatch"},
		"empty":         {variant(first, "9:1", map[string]string{"easier_ru": ""}), "easier_ru is empty"},
		"untranslated":  {variant(first, "9:1", map[string]string{"title_ru": "Feelings"}), "not in Russian"},
		"wrong place":   {variant(first, "9:1", map[string]string{"title_uz": "Чувства"}), "Cyrillic"},
		"unedited copy": {variant(first, "9:1", map[string]string{"title_en": first.Fields["title_en"]}), "same as in"},
		"new goal":      {variant(first, "9:1", map[string]string{keyGoal: "Sleep"}), `goal "Sleep"`},
		"difficulty":    {variant(first, "9:1", map[string]string{keyDifficulty: "Oddiy"}), "unknown difficulty"},
		"ages":          {variant(first, "9:1", map[string]string{keyMaxAge: "12"}), "outside 2-10"},
		"not a number":  {variant(first, "9:1", map[string]string{keyMinutes: "5 daqiqa"}), "not a number"},
	}

	for name, c := range cases {
		res := plan(snap, export{Activities: []version{c.v}}, testGoals)
		if len(res.added) != 0 || !strings.Contains(strings.Join(res.problems, "\n"), c.want) {
			t.Errorf("%s: added %d, problems %q", name, len(res.added), res.problems)
		}
	}

	draft := variant(first, "9:1", nil)
	draft.Block = "DRAFT Day 8"

	if res := plan(snap, export{Activities: []version{draft}}, testGoals); len(res.added)+len(res.problems) != 0 {
		t.Errorf("draft: %+v", res)
	}
}

func TestCompare(t *testing.T) {
	snap := loadSnapshot(t)
	edited := snap.Activities[1]
	edited.Hash = "other"

	page := export{
		Activities: append([]version{edited, {FigmaID: "9:1", Block: "Day 8"}}, snap.Activities[2:]...),
		Others:     []block{{FigmaID: "9:2", Name: "Week 2 tips"}},
	}

	got := compare(snap, page)
	for _, want := range []string{"NEW      Day 8", "EDITED ", "GONE     Feeling Faces", "OTHER    Week 2 tips", "19 activities unchanged"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}

// The generated SQL runs on the real schema: it adds, edits, keeps dashboard edits and undoes it all.
func TestMigration(t *testing.T) {
	url := os.Getenv("TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("TEST_POSTGRES_URL is not set")
	}

	ctx := context.Background()

	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)

	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	exec := func(sql string) {
		t.Helper()

		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatalf("%v\n%s", err, sql)
		}
	}

	snap := loadSnapshot(t)

	// The last imported activity may not be in this database yet; work on one that is.
	old := snap.Activities[0]
	edited := variant(old, old.FigmaID, map[string]string{"title_uz": "Yangi nom"})
	added := variant(old, "9:1", map[string]string{keyDifficulty: "Oʻrtacha"})

	res := plan(snap, export{Activities: []version{edited, added}}, testGoals)
	if len(res.added) != 1 || len(res.edited) != 1 {
		t.Fatalf("plan: %s", res.report())
	}

	exec("UPDATE activities SET title_ru = 'из панели' WHERE id = '" + old.ID + "'")

	read := func(id string) (titleUz, titleRu, descEn, difficulty string, goals int, published bool) {
		t.Helper()

		err := tx.QueryRow(ctx, `SELECT title_uz, title_ru, description_en, difficulty, CARDINALITY(goal_ids), is_published
			FROM activities WHERE id = $1 AND source = 'arabboy'`, id).Scan(&titleUz, &titleRu, &descEn, &difficulty, &goals, &published)
		if err != nil {
			t.Fatalf("read %s: %v", id, err)
		}

		return
	}

	up, down := migrationSQL(res)
	exec(up)

	uz, ru, en, difficulty, goals, published := read(res.added[0].ID)
	if uz != added.Fields["title_uz"] || ru != added.Fields["title_ru"] || en != added.Fields["description_en"] ||
		difficulty != "normal" || goals != 1 || !published {
		t.Errorf("added: %q %q %q %s %d %t", uz, ru, en, difficulty, goals, published)
	}

	if uz, ru, _, _, _, _ := read(old.ID); uz != "Yangi nom" || ru != "из панели" {
		t.Errorf("edited: %q %q", uz, ru)
	}

	exec(down)

	if uz, ru, en, _, _, _ := read(old.ID); uz != old.Fields["title_uz"] || ru != "из панели" || en != old.Fields["description_en"] {
		t.Errorf("after down: %q %q", uz, ru)
	}

	var left int
	if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM activities WHERE id = $1", res.added[0].ID).Scan(&left); err != nil || left != 0 {
		t.Errorf("after down: %d left, %v", left, err)
	}
}
