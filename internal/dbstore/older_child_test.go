package dbstore

import (
	"context"
	"testing"
	"time"

	"gitlab.com/loyihalar/birga/backend/internal/domain"
)

// A child older than MaxChildAge gets the activities made for the exact age first, then those that
// go up to MaxChildAge; younger children never get the older ones.
func TestPick_OlderChild(t *testing.T) {
	s := newTestStore(t)

	inRollbackTx(t, s, func(ctx context.Context) {
		if _, err := s.sqlClientByCtx(ctx).Exec(ctx, `DELETE FROM activities`); err != nil {
			t.Fatalf("cleanup: %v", err)
		}

		goal := testGoal(t, s, ctx, "older child")
		childID := "00000000-0000-4000-8000-0000000000aa"
		ids := map[string]string{}

		for name, a := range map[string]domain.Activity{
			"toddler": activity(goal, 2, 3, true),
			"young":   activity(goal, 4, 6, true),
			"older":   activity(goal, 7, domain.MaxActivityAge, true),
		} {
			a.Source, a.Difficulty = domain.SourceArabboy, domain.DifficultyNormal

			created, err := s.Activity().Create(ctx, a)
			if err != nil {
				t.Fatalf("Create %s: %v", name, err)
			}

			ids[name] = created.ID
		}

		plan := func(age int, exclude ...string) string {
			a, err := s.Plan().Pick(ctx, domain.PlanPick{ChildID: childID, Age: age, GoalID: &goal, ExcludeIDs: exclude, Seed: "1"})
			if err != nil {
				return err.Error()
			}

			return a.ID
		}

		extra := func(age int, exclude ...string) string {
			a, err := s.Extra().Pick(ctx, domain.ExtraPick{ChildID: childID, Age: age, GoalIDs: []string{goal}, ExcludeIDs: exclude}, time.Now())
			if err != nil {
				return err.Error()
			}

			return a.ID
		}

		for name, pick := range map[string]func(int, ...string) string{"plan": plan, "extra": extra} {
			if got := pick(8); got != ids["older"] {
				t.Fatalf("%s, age 8: %s", name, got)
			}

			if got := pick(8, ids["older"]); got != ids["young"] {
				t.Fatalf("%s, age 8, older one used: %s", name, got)
			}

			if got := pick(5); got != ids["young"] {
				t.Fatalf("%s, age 5: %s", name, got)
			}
		}

		got, err := s.Activity().Similar(ctx, domain.SimilarFilter{
			ActivityID: ids["older"], GoalIDs: []string{goal}, ChildID: childID, Age: 8, Limit: 5,
		})
		if err != nil || len(got) != 1 || got[0].ID != ids["young"] {
			t.Fatalf("Similar: %+v %v", got, err)
		}
	})
}
