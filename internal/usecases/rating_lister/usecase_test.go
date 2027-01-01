package ratinglister

import (
	"context"
	"errors"
	"strings"
	"testing"

	"gitlab.com/loyihalar/birga/backend/internal/domain"
	"gitlab.com/loyihalar/birga/backend/internal/errs"
)

type fakeRepo struct {
	got    domain.RatingFilter
	called bool
}

func (f *fakeRepo) Ratings(_ context.Context, fl domain.RatingFilter) ([]domain.Rating, int, error) {
	f.got, f.called = fl, true

	return nil, 0, nil
}

func (f *fakeRepo) RatingSummaries(context.Context, []string) (map[string]domain.RatingSummary, error) {
	f.called = true

	return nil, nil
}

func TestExecute(t *testing.T) {
	r := &fakeRepo{}
	if _, _, err := New(nil, r).Execute(context.Background(), domain.RatingFilter{Search: "  tosh "}); err != nil || r.got.Search != "tosh" {
		t.Fatalf("got %+v %v", r.got, err)
	}

	for name, f := range map[string]domain.RatingFilter{
		"long q":          {Search: strings.Repeat("я", domain.MaxRatingSearchLength+1)},
		"bad activity_id": {ActivityID: "x"},
	} {
		r := &fakeRepo{}
		if _, _, err := New(nil, r).Execute(context.Background(), f); !errors.Is(err, errs.ErrValidation) || r.called {
			t.Errorf("%s: %v called=%v", name, err, r.called)
		}
	}
}

func TestSummaries_NoActivities(t *testing.T) {
	r := &fakeRepo{}
	if got, err := New(nil, r).Summaries(context.Background(), nil); err != nil || len(got) != 0 || r.called {
		t.Fatalf("got %v %v called=%v", got, err, r.called)
	}
}
