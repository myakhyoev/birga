package main

import (
	"context"
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

var testNames = lookup{
	goals: map[string]string{"Understanding feelings": "Emotions"},
	tags:  map[string]tag{"9:2": {Topic: "Food"}, "9:3": {Goal: "Emotions", Topic: "Sleep"}},
}

func loadSnapshot(t *testing.T) snapshot {
	t.Helper()

	var s snapshot
	if err := readJSON("../../"+snapshotPath, &s); err != nil {
		t.Fatal(err)
	}

	return s
}

// variant copies an imported activity under a new Figma id with other texts.
func variant(v item, figmaID string, change map[string]string) item {
	out := item{FigmaID: figmaID, Kind: v.Kind, Block: "Day 8 · A50", Version: "Ages 2-3", Fields: maps.Clone(v.Fields)}

	for _, k := range kinds[v.Kind].keys {
		if !strings.HasPrefix(k, "goal_") && len(k) > 3 && k[len(k)-3] == '_' {
			if strings.HasSuffix(k, "_ru") {
				out.Fields[k] = "Новое " + figmaID + ": it's " + k
			} else {
				out.Fields[k] = "New " + figmaID + ": it's " + k
			}
		}
	}

	maps.Copy(out.Fields, change)
	out.Hash = hashFields(out.Kind, out.Fields)

	return out
}

func TestSnapshotHashes(t *testing.T) {
	for _, v := range loadSnapshot(t).Items {
		if got := hashFields(v.Kind, v.Fields); got != v.Hash {
			t.Errorf("%s: hash %s, want %s", v.FigmaID, got, v.Hash)
		}
	}
}

func TestPlan_Problems(t *testing.T) {
	snap := loadSnapshot(t)
	first := snap.Items[0]

	broken := variant(first, "9:1", nil)
	broken.Fields["title_en"] = "changed on the way"

	cases := map[string]struct {
		v    item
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
		res := plan(snap, export{Items: []item{c.v}}, testNames)
		if len(res.added) != 0 || !strings.Contains(strings.Join(res.problems, "\n"), c.want) {
			t.Errorf("%s: added %d, problems %q", name, len(res.added), res.problems)
		}
	}

	draft := variant(first, "9:1", nil)
	draft.Block = "DRAFT Day 8"

	if res := plan(snap, export{Items: []item{draft}}, testNames); len(res.added)+len(res.problems) != 0 {
		t.Errorf("draft: %+v", res)
	}
}

func TestCompare(t *testing.T) {
	snap := loadSnapshot(t)
	edited := snap.Items[1]
	edited.Hash = "other"

	page := export{
		Items:  append([]item{edited, {FigmaID: "9:1", Block: "Day 8"}}, snap.Items[2:]...),
		Others: []block{{FigmaID: "9:2", Name: "Week 2 push texts"}},
	}

	got := compare(snap, page)
	for _, want := range []string{"NEW      Day 8", "EDITED ", "GONE     Feeling Faces", "OTHER    Week 2 push texts", "items unchanged"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}

// The generated SQL runs on the real schema: it adds, edits, keeps dashboard edits and undoes it all.
func TestMigration(t *testing.T) {
	ctx, tx := beginTx(t)

	exec := func(sql string) {
		t.Helper()

		if _, err := tx.Exec(ctx, sql); err != nil {
			t.Fatalf("%v\n%s", err, sql)
		}
	}

	snap := loadSnapshot(t)

	// The last imported activity may not be in this database yet; work on one that is.
	old := snap.Items[0]
	edited := variant(old, old.FigmaID, map[string]string{"title_uz": "Yangi nom"})
	added := variant(old, "9:1", map[string]string{keyDifficulty: "Oʻrtacha"})

	res := plan(snap, export{Items: []item{edited, added}}, testNames)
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

func newItem(kind, figmaID string, fields map[string]string) item {
	return item{FigmaID: figmaID, Kind: kind, Block: "Week 2", Version: figmaID, Fields: fields, Hash: hashFields(kind, fields)}
}

func tipFields() map[string]string {
	return map[string]string{"text_uz": "Yangi maslahat", "text_ru": "Новый совет", "text_en": "A new tip"}
}

func TestPlan_TipProblems(t *testing.T) {
	snap := loadSnapshot(t)

	long := tipFields()
	long["text_ru"] = strings.Repeat("д", 501)

	for want, v := range map[string]item{
		"no topic chosen": newItem(kindTip, "8:8", tipFields()),
		"no goal chosen":  newItem(kindRead, "8:8", tipFields()),
		"501 characters":  newItem(kindTip, "9:2", long),
	} {
		res := plan(snap, export{Items: []item{v}}, testNames)
		if len(res.added) != 0 || !strings.Contains(strings.Join(res.problems, "\n"), want) {
			t.Errorf("%s: added %d, problems %q", want, len(res.added), res.problems)
		}
	}
}

func beginTx(t *testing.T) (context.Context, pgx.Tx) {
	t.Helper()

	url := os.Getenv("TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("TEST_POSTGRES_URL is not set")
	}

	ctx := context.Background()

	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close(ctx) }) // closing rolls back

	return ctx, tx
}

func TestMigration_TipAndRead(t *testing.T) {
	ctx, tx := beginTx(t)

	res := plan(loadSnapshot(t), export{Items: []item{
		newItem(kindTip, "9:2", tipFields()),
		newItem(kindRead, "9:3", map[string]string{
			"title_uz": "Sarlavha", "title_ru": "Заголовок", "title_en": "It's a title",
			"body_uz": "Matn", "body_ru": "Текст", "body_en": strings.Repeat("word ", 151) + "end",
		}),
	}}, testNames)
	if len(res.added) != 2 {
		t.Fatal(res.report())
	}

	up, down := migrationSQL(res)
	if _, err := tx.Exec(ctx, up); err != nil {
		t.Fatalf("%v\n%s", err, up)
	}

	var text, topic, title, goal, source string

	var minutes int

	err := tx.QueryRow(ctx, `SELECT t.text_ru, tt.name_en, a.title_en, g.name_en, a.source, a.expected_read_time
		FROM tips t JOIN topics tt ON tt.id = t.topic_id, articles a JOIN goals g ON g.id = a.goal_id
		WHERE t.id = $1 AND a.id = $2 AND t.status = 'published' AND a.status = 'published'`, res.added[0].ID, res.added[1].ID).
		Scan(&text, &topic, &title, &goal, &source, &minutes)
	if err != nil {
		t.Fatal(err)
	}

	if text != "Новый совет" || topic != "Food" || title != "It's a title" || goal != "Emotions" || source != "arabboy" || minutes != 2 {
		t.Errorf("got %q %q %q %q %q %d", text, topic, title, goal, source, minutes)
	}

	if _, err := tx.Exec(ctx, down); err != nil {
		t.Fatalf("%v\n%s", err, down)
	}
}

// Every item of the snapshot is in a migrated database: its migration exists and found its goal or
// topic.
func TestSnapshotIsMigrated(t *testing.T) {
	ctx, tx := beginTx(t)

	for _, v := range loadSnapshot(t).Items {
		var n int
		if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM "+kinds[v.Kind].table+" WHERE id = $1", v.ID).Scan(&n); err != nil || n != 1 {
			t.Errorf("%s %s (%s): %d rows, %v", v.Kind, v.ID, v.name(), n, err)
		}
	}
}
