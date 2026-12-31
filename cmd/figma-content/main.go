// Command figma-content turns new and edited activities, tips and short reads of the Figma page "Content" into a
// migration. It works on what seeds/figma/read-content.js returned from Figma and on the
// snapshot of what was imported before (seeds/figma/content.json). See docs/figma-content.md.
//
//	figma-content check  list.json    what is new, edited or gone since the last import
//	figma-content import export.json  write the migration and the snapshot for these items
//	figma-content seen   list.json    remember the other blocks (push texts, ...) as dealt with
package main

import (
	"fmt"
	"os"
)

const (
	snapshotPath  = "seeds/figma/content.json"
	goalsPath     = "seeds/figma/goals.json"
	tagsPath      = "seeds/figma/tags.json"
	migrationsDir = "migrations"
	argCount      = 3
)

func main() {
	if len(os.Args) != argCount {
		fmt.Fprintln(os.Stderr, "usage: figma-content check|import|seen <file.json> (from the repository root)")
		os.Exit(1)
	}

	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "figma-content:", err)
		os.Exit(1)
	}
}

func run(command, path string) error {
	var page export
	if err := readJSON(path, &page); err != nil {
		return err
	}

	var snap snapshot
	if err := readJSON(snapshotPath, &snap); err != nil {
		return err
	}

	switch command {
	case "check":
		fmt.Print(compare(snap, page))

		return nil
	case "seen":
		snap.Others = page.Others

		return writeJSON(snapshotPath, snap)
	case "import":
		return importPage(snap, page)
	default:
		return fmt.Errorf("unknown command %q", command)
	}
}

func importPage(snap snapshot, page export) error {
	var names lookup
	if err := readJSON(goalsPath, &names.goals); err != nil {
		return err
	}

	if err := readJSON(tagsPath, &names.tags); err != nil {
		return err
	}

	res := plan(snap, page, names)
	fmt.Print(res.report())

	if len(res.added)+len(res.edited) == 0 {
		return nil
	}

	name, err := writeMigration(migrationsDir, res)
	if err != nil {
		return err
	}

	fmt.Println("wrote", name)

	return writeJSON(snapshotPath, res.snap)
}
