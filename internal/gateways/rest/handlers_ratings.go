package rest

import (
	"time"

	"github.com/gin-gonic/gin"

	"gitlab.com/loyihalar/birga/backend/internal/domain"
)

// ListRatings godoc swagger
// @Summary lists the star ratings users gave to finished activities, newest first
// @Description - ratings of deleted activities stay listed; user_id, user_name and username are null for a deleted user
// @Tags admin
// @Security AdminKey
// @Produce json
// @Param activity_id query string false "only ratings of this activity (UUID)"
// @Param q query string false "text the activity title, user name or username contains, ignoring case (at most 100 characters)"
// @Param limit query int false "page size (default 20, max 100)"
// @Param offset query int false "offset"
// @Success 200 {object} rest.R{data=rest.ratingListView}
// @Failure 400 {object} rest.BadRequestResponse
// @Failure 401 {object} rest.UnauthorizedResponse
// @Failure 422 {object} rest.UnprocessableContentResponse
// @Failure 500 {object} rest.InternalServerErrorResponse
// @Router /v1/admin/ratings [GET]
func (s *Server) ListRatings() gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, offset, err := parsePagination(c)
		if err != nil {
			Return(c, nil, err)

			return
		}

		items, total, err := s.ratings.Execute(c.Request.Context(), domain.RatingFilter{
			ActivityID: c.Query("activity_id"), Search: c.Query("q"), Limit: limit, Offset: offset,
		})
		if err != nil {
			Return(c, nil, err)

			return
		}

		views := make([]ratingView, 0, len(items))
		for _, r := range items {
			views = append(views, ratingView{
				ID: r.CompletionID, Rating: r.Rating, ActivityID: r.ActivityID,
				ActivityTitleUz: r.ActivityTitleUz, ActivityTitleRu: r.ActivityTitleRu, ActivityTitleEn: r.ActivityTitleEn,
				UserID: r.UserID, UserName: r.UserName, Username: r.Username,
				CompletedOn: r.CompletedOn.Format(time.DateOnly), RatedAt: r.RatedAt,
			})
		}

		Return(c, ratingListView{Items: views, Total: total, Limit: limit, Offset: offset}, nil)
	}
}

type ratingView struct {
	// ID is the id of the completion the rating belongs to.
	ID              string    `json:"id" example:"5d2f8a90-1c3b-4e6f-8a7d-9b0c1d2e3f4a"`
	Rating          float64   `json:"rating" example:"4.5"`
	ActivityID      string    `json:"activity_id" example:"7b0c1f1e-2d7a-4d8e-9a55-0f4a0d7f9c11"`
	ActivityTitleUz string    `json:"activity_title_uz" example:"Rangli toshlar"`
	ActivityTitleRu string    `json:"activity_title_ru" example:"Цветные камни"`
	ActivityTitleEn string    `json:"activity_title_en" example:"Colourful stones"`
	UserID          *string   `json:"user_id" example:"9a8b7c6d-5e4f-4a3b-2c1d-0e9f8a7b6c5d"`
	UserName        *string   `json:"user_name" example:"Dilnoza"`
	Username        *string   `json:"username" example:"dilnoza_95"`
	CompletedOn     string    `json:"completed_on" example:"2027-01-01"`
	RatedAt         time.Time `json:"rated_at"`
}

type ratingListView struct {
	Items  []ratingView `json:"items"`
	Total  int          `json:"total" example:"42"`
	Limit  int          `json:"limit" example:"20"`
	Offset int          `json:"offset" example:"0"`
}

// adminActivityView is an activity as the admin GET endpoints return it, with its rating summary.
type adminActivityView struct {
	activityView
	// RatingAvg is the average of the stars, rounded to two decimals; null when nobody rated it.
	RatingAvg   *float64 `json:"rating_avg" example:"4.25"`
	RatingCount int      `json:"rating_count" example:"18"`
}

type adminActivityListView struct {
	Items  []adminActivityView `json:"items"`
	Total  int                 `json:"total" example:"42"`
	Limit  int                 `json:"limit" example:"20"`
	Offset int                 `json:"offset" example:"0"`
}

// adminActivityViews adds the rating summaries to the activities.
func (s *Server) adminActivityViews(c *gin.Context, items []domain.Activity) ([]adminActivityView, error) {
	ids := make([]string, 0, len(items))
	for i := range items {
		ids = append(ids, items[i].ID)
	}

	sums, err := s.ratings.Summaries(c.Request.Context(), ids)
	if err != nil {
		return nil, err
	}

	views := make([]adminActivityView, 0, len(items))

	for i := range items {
		v := adminActivityView{activityView: toActivityView(items[i])}
		if sum, ok := sums[items[i].ID]; ok {
			v.RatingAvg, v.RatingCount = &sum.Average, sum.Count
		}

		views = append(views, v)
	}

	return views, nil
}
