package dbstore

import (
	"context"
	"testing"
	"time"

	"gitlab.com/loyihalar/birga/backend/internal/domain"
)

func TestCompletionRepo_Rating(t *testing.T) {
	s := newTestStore(t)

	inRollbackTx(t, s, func(ctx context.Context) {
		mom, child := parentAndChild(t, s, ctx, 4)
		a := publishedActivity(t, s, ctx)

		record := func(day time.Time, note *string, rating *float64) domain.Completion {
			t.Helper()

			c, _, err := s.Completion().Create(ctx, domain.Completion{
				ChildID: child.ID, ActivityID: a.ID, UserID: &mom.ID, CompletedOn: day, Note: note, Rating: rating,
			})
			if err != nil {
				t.Fatalf("Create: %v", err)
			}

			return c
		}

		stars := func(v float64) *float64 { return &v }

		// An old app sends only a note: no rating, and not in the ratings list.
		if c := record(oct3, strPtr("zo'r"), nil); c.Rating != nil || *c.Note != "zo'r" {
			t.Fatalf("note only: %+v", c)
		}

		if _, total, err := s.Completion().Ratings(ctx, domain.RatingFilter{ActivityID: a.ID, Limit: 10}); err != nil || total != 0 {
			t.Fatalf("unrated completion listed: total=%d %v", total, err)
		}

		// Rating it later keeps the note; sending the note again keeps the rating; a new rating replaces it.
		if c := record(oct3, nil, stars(3.5)); *c.Rating != 3.5 || *c.Note != "zo'r" {
			t.Fatalf("rating added: %+v", c)
		}

		if c := record(oct3, strPtr("yaxshi"), nil); c.Rating == nil || *c.Rating != 3.5 || *c.Note != "yaxshi" {
			t.Fatalf("rating lost: %+v", c)
		}

		if c := record(oct3, nil, stars(4.5)); *c.Rating != 4.5 {
			t.Fatalf("rating not replaced: %+v", c)
		}

		record(oct3.AddDate(0, 0, 1), nil, stars(4))

		third := record(oct3.AddDate(0, 0, 2), nil, stars(5))
		if _, err := s.sqlClientByCtx(ctx).Exec(ctx,
			`UPDATE activity_completions SET rated_at = NOW() + INTERVAL '1 hour' WHERE id = $1`, third.ID); err != nil {
			t.Fatalf("set rated_at: %v", err)
		}

		page, total, err := s.Completion().Ratings(ctx, domain.RatingFilter{ActivityID: a.ID, Limit: 2})
		if err != nil || total != 3 || len(page) != 2 || page[0].CompletionID != third.ID || page[0].Rating != 5 ||
			page[0].UserID == nil || *page[0].UserID != mom.ID || page[0].ActivityTitleRu != "т" {
			t.Fatalf("Ratings: %+v total=%d %v", page, total, err)
		}

		sums, err := s.Completion().RatingSummaries(ctx, []string{a.ID, child.ID})
		if want := (domain.RatingSummary{Average: 4.5, Count: 3}); err != nil || len(sums) != 1 || sums[a.ID] != want {
			t.Fatalf("RatingSummaries: %+v %v", sums, err)
		}
	})
}

func TestCompletionRepo_RatingsSearchAndDeleted(t *testing.T) {
	s := newTestStore(t)

	inRollbackTx(t, s, func(ctx context.Context) {
		mom, child := parentAndChild(t, s, ctx, 4)
		a := publishedActivity(t, s, ctx)
		rating := 2.5

		if _, err := s.sqlClientByCtx(ctx).Exec(ctx, `UPDATE users SET name = 'Dilnoza Q', username = 'dq_95' WHERE id = $1`, mom.ID); err != nil {
			t.Fatalf("name user: %v", err)
		}

		if _, err := s.sqlClientByCtx(ctx).Exec(ctx, `UPDATE activities SET title_en = 'Zebra walk' WHERE id = $1`, a.ID); err != nil {
			t.Fatalf("name activity: %v", err)
		}

		if _, _, err := s.Completion().Create(ctx, domain.Completion{
			ChildID: child.ID, ActivityID: a.ID, UserID: &mom.ID, CompletedOn: oct3, Rating: &rating,
		}); err != nil {
			t.Fatalf("Create: %v", err)
		}

		find := func(q string) []domain.Rating {
			t.Helper()

			items, total, err := s.Completion().Ratings(ctx, domain.RatingFilter{ActivityID: a.ID, Search: q, Limit: 10})
			if err != nil || total != len(items) {
				t.Fatalf("Ratings %q: total=%d %v", q, total, err)
			}

			return items
		}

		for q, want := range map[string]int{"zebra": 1, "dilnoza": 1, "DQ_95": 1, "dqx95": 0, "%": 0} {
			if got := find(q); len(got) != want {
				t.Errorf("q=%q: %d ratings, want %d", q, len(got), want)
			}
		}

		if err := s.Activity().Delete(ctx, a.ID); err != nil {
			t.Fatalf("Delete activity: %v", err)
		}

		if err := s.User().Delete(ctx, mom.ID); err != nil {
			t.Fatalf("Delete user: %v", err)
		}

		got := find("")
		if len(got) != 1 || got[0].ActivityTitleEn != "Zebra walk" || got[0].UserID != nil || got[0].UserName != nil || got[0].Username != nil {
			t.Fatalf("after deletes: %+v", got)
		}
	})
}
