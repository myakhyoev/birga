# Content from Figma

Arabboy writes activities, tips and short reads on the page "Content" (`404:7060`) of the Birga Figma file
(`fl6ctvu711m5zwAwi0Gl4I`). `cmd/figma-content` turns what is new or edited there into a database
migration, which the normal deploy applies. The first 21 activities came in by hand with
`000030_arabboy_activities`; they are the start of the snapshot.

| File | What it is |
|---|---|
| `seeds/figma/read-content.js` | read-only script for the Figma MCP tool `use_figma`: lists the page with a hash per item, or returns the full texts of chosen ones |
| `seeds/figma/content.json` | snapshot: every imported item with its Figma id, database id, hash and fields |
| `seeds/figma/goals.json` | goal on the page (English) to `goals.name_en` in the app |
| `seeds/figma/tags.json` | topic of each tip, goal and topic of each short read (names in English, by Figma id) |
| `cmd/figma-content` | compares, checks, and writes the migration and the snapshot |

## Running an import

1. Run `read-content.js` as it is and save the result as `list.json`.
2. `go run ./cmd/figma-content check list.json` lists `NEW`, `EDITED`, `DRAFT`, `GONE` and `OTHER`.
3. Put the ids of the new and edited items in `IDS`, run the script again and save the result
   as `export.json`. One Figma call returns at most 64 KB, so take about six items at a time
   and join the `items` lists. For a new tip or short read, choose its topic and goal in `tags.json`.
4. `go run ./cmd/figma-content import export.json` writes the next migration (up and down) and
   updates the snapshot. Commit both in one pull request; merging it deploys.
5. `go run ./cmd/figma-content seen list.json` records the other blocks (push texts, check-in,
   wellbeing) as looked at. They are reported, not imported.

## Rules

- A block's first text says what it holds: `ACTIVITY` (each age version is one activity), `TIPS` or
  `READS`. Copy an existing block to make a new one: the labels ("Nomi", "Tavsif", ...) say which field a text is.
- A block or version with "draft" in its name is skipped until the word is removed.
- An activity goes in only when it is complete: every field in all three languages, Russian in
  Cyrillic and the others not, a known difficulty and goal, ages within 2-10, 1 to 60 minutes, and
  no title or description equal to another activity's. Otherwise it is printed as `PROBLEM`, left
  out, and shows up again next time. The rest of the batch still goes in.
- The hash is computed inside Figma and again here, so a text damaged on the way is refused.
- Difficulty: Oson is `easy`, Odatdagi and Oʻrtacha are `normal`, Qiyin is `difficult`.
- A new activity gets `source = 'arabboy'` and is published. If its goal is missing in the database
  when the migration runs, it goes in unpublished and without a goal.
- An edited text replaces the stored one only where that is still the text imported before, so
  edits made in the dashboard stay.
- An activity removed from the page (`GONE`) stays in the app; hide it in the dashboard.
- Tips go to `tips`, short reads to `articles` (`source = 'arabboy'`; tips have no source). The page
  gives no topic, goal or age for them, so the topic and goal come from `tags.json`, the ages are
  2-6 and the reading time is counted at 150 words a minute. They go in published. A tip whose topic,
  or a read whose goal, is missing in the database is not added; `TestSnapshotIsMigrated` finds that.
- Not imported, because there is no field: Free or Pro, the printable sheet, the day number, and the
  source, link and linked word of tips and short reads (they are kept in the snapshot).
