package rest

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"gitlab.com/loyihalar/birga/backend/internal/domain"
)

type fakeRatings struct {
	got  domain.RatingFilter
	sums map[string]domain.RatingSummary
	err  error
}

func (f *fakeRatings) Execute(_ context.Context, fl domain.RatingFilter) ([]domain.Rating, int, error) {
	f.got = fl

	return []domain.Rating{{CompletionID: testID, Rating: 4.5, CompletedOn: time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)}}, 1, f.err
}

func (f *fakeRatings) Summaries(context.Context, []string) (map[string]domain.RatingSummary, error) {
	return f.sums, f.err
}

func TestListRatings(t *testing.T) {
	s, d := newTestServer(testAdminKey)

	code, r := do(t, s, http.MethodGet, "/v1/admin/ratings?activity_id="+testID+"&q=tosh&limit=5", "", adminJSON)
	items := string(mustJSON(t, r.Data)["items"])

	if code != http.StatusOK || !strings.Contains(items, `"rating":4.5`) || !strings.Contains(items, `"completed_on":"2027-01-01"`) ||
		!strings.Contains(items, `"user_id":null`) {
		t.Fatalf("got %d %s", code, items)
	}

	if want := (domain.RatingFilter{ActivityID: testID, Search: "tosh", Limit: 5}); d.ratings.got != want {
		t.Errorf("filter = %+v", d.ratings.got)
	}

	if code, _ := do(t, s, http.MethodGet, "/v1/admin/ratings", "", bearer); code != http.StatusForbidden {
		t.Errorf("a parent must not read ratings: %d", code)
	}
}

func TestAdminActivities_RatingSummary(t *testing.T) {
	s, d := newTestServer(testAdminKey)
	path := "/v1/admin/activities/" + testID

	_, r := do(t, s, http.MethodGet, path, "", adminJSON)
	if data := mustJSON(t, r.Data); string(data["rating_avg"]) != "null" || string(data["rating_count"]) != "0" {
		t.Errorf("unrated: %+v", r.Data)
	}

	d.ratings.sums = map[string]domain.RatingSummary{testID: {Average: 4.25, Count: 2}}

	_, r = do(t, s, http.MethodGet, path, "", adminJSON)
	if data := mustJSON(t, r.Data); string(data["rating_avg"]) != "4.25" || string(data["rating_count"]) != "2" || string(data["id"]) != `"`+testID+`"` {
		t.Errorf("rated: %+v", r.Data)
	}

	_, r = do(t, s, http.MethodGet, "/v1/admin/activities", "", adminJSON)
	if items := string(mustJSON(t, r.Data)["items"]); !strings.Contains(items, `"rating_avg":4.25`) {
		t.Errorf("admin list: %s", items)
	}

	_, r = do(t, s, http.MethodGet, "/v1/activities/"+testID, "", nil)
	if _, ok := mustJSON(t, r.Data)["rating_avg"]; ok {
		t.Errorf("the app endpoint must not carry ratings: %+v", r.Data)
	}
}
