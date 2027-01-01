package rest

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"gitlab.com/loyihalar/birga/backend/internal/domain"
	"gitlab.com/loyihalar/birga/backend/internal/errs"
	"gitlab.com/loyihalar/birga/backend/pkg/logger"
)

const healthTimeout = 2 * time.Second

// Ping godoc swagger
// @Summary liveness probe
// @Tags system
// @Produce json
// @Success 200 {object} rest.R
// @Router /ping [GET]
func (s *Server) Ping() gin.HandlerFunc {
	return func(c *gin.Context) {
		Return(c, "Pong", nil)
	}
}

// Health godoc swagger
// @Summary readiness probe
// @Description Checks that the database is reachable.
// @Tags system
// @Produce json
// @Success 200 {object} rest.R
// @Failure 503 {object} rest.ServiceUnavailableResponse
// @Router /health [GET]
func (s *Server) Health() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), healthTimeout)
		defer cancel()

		if err := s.health.Ping(ctx); err != nil {
			logger.WithContext(s.l, ctx).Error("health.Ping", zap.Error(err))
			fail(c, http.StatusServiceUnavailable, _errCodeUnavailable, "database or redis unavailable")

			return
		}

		Return(c, "OK", nil)
	}
}

// CreateActivityRequest is the body of POST /v1/admin/activities.
type CreateActivityRequest struct {
	TitleUz         string   `json:"title_uz" example:"Rangli toshlar"`
	TitleRu         string   `json:"title_ru" example:"Цветные камни"`
	TitleEn         string   `json:"title_en" example:"Colourful stones"`
	DescriptionUz   string   `json:"description_uz" example:"Toshlarni rangi bo'yicha saralang"`
	DescriptionRu   string   `json:"description_ru" example:"Сортируйте камни по цвету"`
	DescriptionEn   string   `json:"description_en" example:"Sort the stones by colour"`
	MainIdeaUz      string   `json:"main_idea_uz" example:"Bola ranglarni nomlab, ularni farqlashni o'rganadi."`
	MainIdeaRu      string   `json:"main_idea_ru" example:"Называя цвета, ребёнок учится их различать."`
	MainIdeaEn      string   `json:"main_idea_en" example:"Naming colours helps the child tell them apart."`
	EasierUz        string   `json:"easier_uz" example:"Faqat ikki rangdan boshlang"`
	EasierRu        string   `json:"easier_ru" example:"Начните только с двух цветов"`
	EasierEn        string   `json:"easier_en" example:"Start with only two colours"`
	HarderUz        string   `json:"harder_uz" example:"Toshlarni o'lchami bo'yicha ham saralang"`
	HarderRu        string   `json:"harder_ru" example:"Сортируйте камни ещё и по размеру"`
	HarderEn        string   `json:"harder_en" example:"Also sort the stones by size"`
	Difficulty      string   `json:"difficulty" example:"normal" enums:"easy,normal,difficult"`
	Source          string   `json:"source" example:"admin" enums:"test,admin,harvard,ai,arabboy"`
	PhotoID         *string  `json:"photo_id" example:"3f1d2c4b-8a9e-4b7c-9d2e-1a2b3c4d5e6f"`
	GoalIDs         []string `json:"goal_ids" example:"2b6f0cc9-0f3e-4b1a-9a7e-5d8c3e2f1a00"`
	MinAge          int      `json:"min_age" example:"3" minimum:"2" maximum:"10"`
	MaxAge          int      `json:"max_age" example:"5" minimum:"2" maximum:"10"`
	DurationMinutes int      `json:"duration_minutes" example:"10" minimum:"1" maximum:"60"`
	IsPublished     bool     `json:"is_published" example:"true"`
}

// CreateActivity godoc swagger
// @Summary creates an activity
// @Description - title/description are required in both Uzbek (uz) and Russian (ru)
// @Description - goal_ids lists 1 to 5 goals the activity serves, ids from GET /v1/goals; each must be an
// @Description   active goal (422), repeats are stored once
// @Description - min_age/max_age are child ages in years, within 2..10
// @Description - main_idea_uz/ru/en are optional (the "Katta g'oya" box); empty hides the box in the app
// @Description - difficulty is easy, normal or difficult (default normal); plans pick normal ones first
// @Description - source is where the activity comes from: test, admin, harvard, ai or arabboy (default admin)
// @Description - photo_id is an optional picture, an id from POST /v1/media or /v1/admin/media (422 if unknown)
// @Tags admin
// @Security AdminKey
// @Accept json
// @Produce json
// @Param body body CreateActivityRequest true "activity"
// @Success 200 {object} rest.R{data=rest.activityView}
// @Failure 400 {object} rest.BadRequestResponse
// @Failure 401 {object} rest.UnauthorizedResponse
// @Failure 422 {object} rest.UnprocessableContentResponse
// @Failure 500 {object} rest.InternalServerErrorResponse
// @Router /v1/admin/activities [POST]
func (s *Server) CreateActivity() gin.HandlerFunc {
	return func(c *gin.Context) {
		var req CreateActivityRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			Return(c, nil, errs.Errf(errs.ErrBadRequest, "invalid JSON body: %s", err.Error()))

			return
		}

		a, err := s.activityCreator.Execute(c.Request.Context(), domain.Activity{
			TitleUz:         req.TitleUz,
			TitleRu:         req.TitleRu,
			TitleEn:         req.TitleEn,
			DescriptionUz:   req.DescriptionUz,
			DescriptionRu:   req.DescriptionRu,
			DescriptionEn:   req.DescriptionEn,
			MainIdeaUz:      req.MainIdeaUz,
			MainIdeaRu:      req.MainIdeaRu,
			MainIdeaEn:      req.MainIdeaEn,
			EasierUz:        req.EasierUz,
			EasierRu:        req.EasierRu,
			EasierEn:        req.EasierEn,
			HarderUz:        req.HarderUz,
			HarderRu:        req.HarderRu,
			HarderEn:        req.HarderEn,
			Difficulty:      req.Difficulty,
			Source:          req.Source,
			PhotoID:         req.PhotoID,
			GoalIDs:         req.GoalIDs,
			MinAge:          req.MinAge,
			MaxAge:          req.MaxAge,
			DurationMinutes: req.DurationMinutes,
			IsPublished:     req.IsPublished,
		})
		if err != nil {
			Return(c, nil, err)

			return
		}

		Return(c, toActivityView(a), nil)
	}
}

// ListActivities godoc swagger
// @Summary lists published activities
// @Tags activities
// @Produce json
// @Param age query int false "child age in years (2..10)"
// @Param goal_id query string false "goal id (UUID) from GET /v1/goals"
// @Param q query string false "text the Uzbek or Russian title contains, ignoring case (at most 100 characters)"
// @Param difficulty query string false "only activities of this level" Enums(easy, normal, difficult)
// @Param limit query int false "page size (default 20, max 100)"
// @Param offset query int false "offset"
// @Success 200 {object} rest.R{data=rest.activityListView}
// @Failure 400 {object} rest.BadRequestResponse
// @Failure 422 {object} rest.UnprocessableContentResponse
// @Failure 500 {object} rest.InternalServerErrorResponse
// @Router /v1/activities [GET]
func (s *Server) ListActivities() gin.HandlerFunc {
	return s.listActivities(true)
}

// AdminListActivities godoc swagger
// @Summary lists all activities, including unpublished, with their average rating
// @Tags admin
// @Security AdminKey
// @Produce json
// @Param age query int false "child age in years (2..10)"
// @Param goal_id query string false "goal id (UUID) from GET /v1/goals"
// @Param q query string false "text the Uzbek or Russian title contains, ignoring case (at most 100 characters)"
// @Param difficulty query string false "only activities of this level" Enums(easy, normal, difficult)
// @Param status query string false "published or draft; omitted lists both" Enums(published, draft)
// @Param source query string false "only activities of this source" Enums(test, admin, harvard, ai, arabboy)
// @Param limit query int false "page size (default 20, max 100)"
// @Param offset query int false "offset"
// @Success 200 {object} rest.R{data=rest.adminActivityListView}
// @Failure 400 {object} rest.BadRequestResponse
// @Failure 401 {object} rest.UnauthorizedResponse
// @Failure 422 {object} rest.UnprocessableContentResponse
// @Failure 500 {object} rest.InternalServerErrorResponse
// @Router /v1/admin/activities [GET]
func (s *Server) AdminListActivities() gin.HandlerFunc {
	return s.listActivities(false)
}

func (s *Server) listActivities(publishedOnly bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, offset, err := parsePagination(c)
		if err != nil {
			Return(c, nil, err)

			return
		}

		age, err := parseOptionalInt(c, "age")
		if err != nil {
			Return(c, nil, err)

			return
		}

		maxMinutes, err := parseOptionalInt(c, "max_minutes")
		if err != nil {
			Return(c, nil, err)

			return
		}

		f := domain.ActivityFilter{
			MaxMinutes:    maxMinutes,
			Age:           age,
			GoalID:        c.Query("goal_id"),
			Search:        c.Query("q"),
			Difficulty:    c.Query("difficulty"),
			PublishedOnly: publishedOnly,
			Limit:         limit,
			Offset:        offset,
		}
		if !publishedOnly {
			f.Status = c.Query("status")
			f.Source = c.Query("source")
		}

		items, total, err := s.activityLister.Execute(c.Request.Context(), f)
		if err != nil {
			Return(c, nil, err)

			return
		}

		if !publishedOnly {
			views, err := s.adminActivityViews(c, items)
			if err != nil {
				Return(c, nil, err)

				return
			}

			Return(c, adminActivityListView{Items: views, Total: total, Limit: limit, Offset: offset}, nil)

			return
		}

		views := make([]activityView, 0, len(items))
		for i := range items {
			views = append(views, toActivityView(items[i]))
		}

		Return(c, activityListView{Items: views, Total: total, Limit: limit, Offset: offset}, nil)
	}
}

// GetActivity godoc swagger
// @Summary returns a published activity
// @Tags activities
// @Produce json
// @Param id path string true "activity id (UUID)"
// @Success 200 {object} rest.R{data=rest.activityView}
// @Failure 400 {object} rest.BadRequestResponse
// @Failure 404 {object} rest.NotFoundResponse
// @Failure 500 {object} rest.InternalServerErrorResponse
// @Router /v1/activities/{id} [GET]
func (s *Server) GetActivity() gin.HandlerFunc {
	return s.getActivity(false)
}

// AdminGetActivity godoc swagger
// @Summary returns an activity, including unpublished, with its average rating
// @Tags admin
// @Security AdminKey
// @Produce json
// @Param id path string true "activity id (UUID)"
// @Success 200 {object} rest.R{data=rest.adminActivityView}
// @Failure 400 {object} rest.BadRequestResponse
// @Failure 401 {object} rest.UnauthorizedResponse
// @Failure 404 {object} rest.NotFoundResponse
// @Failure 500 {object} rest.InternalServerErrorResponse
// @Router /v1/admin/activities/{id} [GET]
func (s *Server) AdminGetActivity() gin.HandlerFunc {
	return s.getActivity(true)
}

func (s *Server) getActivity(includeUnpublished bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := ValidateUUID(id); err != nil {
			Return(c, nil, err)

			return
		}

		a, err := s.activityGetter.Execute(c.Request.Context(), id, includeUnpublished)
		if err != nil {
			Return(c, nil, err)

			return
		}

		if includeUnpublished {
			views, err := s.adminActivityViews(c, []domain.Activity{a})
			if err != nil {
				Return(c, nil, err)

				return
			}

			Return(c, views[0], nil)

			return
		}

		Return(c, toActivityView(a), nil)
	}
}

// UpdateActivityRequest is the body of PATCH /v1/admin/activities/{id}. Omitted or null fields are
// left unchanged.
type UpdateActivityRequest struct {
	TitleUz       *string `json:"title_uz" example:"Rangli toshlar"`
	TitleRu       *string `json:"title_ru" example:"Цветные камни"`
	TitleEn       *string `json:"title_en" example:"Colourful stones"`
	DescriptionUz *string `json:"description_uz" example:"Toshlarni rangi bo'yicha saralang"`
	DescriptionRu *string `json:"description_ru" example:"Сортируйте камни по цвету"`
	DescriptionEn *string `json:"description_en" example:"Sort the stones by colour"`
	MainIdeaUz    *string `json:"main_idea_uz" example:"Bola ranglarni nomlab, ularni farqlashni o'rganadi."`
	MainIdeaRu    *string `json:"main_idea_ru" example:"Называя цвета, ребёнок учится их различать."`
	MainIdeaEn    *string `json:"main_idea_en" example:"Naming colours helps the child tell them apart."`
	EasierUz      *string `json:"easier_uz" example:"Faqat ikki rangdan boshlang"`
	EasierRu      *string `json:"easier_ru" example:"Начните только с двух цветов"`
	EasierEn      *string `json:"easier_en" example:"Start with only two colours"`
	HarderUz      *string `json:"harder_uz" example:"Toshlarni o'lchami bo'yicha ham saralang"`
	HarderRu      *string `json:"harder_ru" example:"Сортируйте камни ещё и по размеру"`
	HarderEn      *string `json:"harder_en" example:"Also sort the stones by size"`
	Difficulty    *string `json:"difficulty" example:"easy" enums:"easy,normal,difficult"`
	Source        *string `json:"source" example:"harvard" enums:"test,admin,harvard,ai,arabboy"`
	// PhotoID "" removes the picture.
	PhotoID         *string  `json:"photo_id" example:"3f1d2c4b-8a9e-4b7c-9d2e-1a2b3c4d5e6f"`
	GoalIDs         []string `json:"goal_ids" example:"2b6f0cc9-0f3e-4b1a-9a7e-5d8c3e2f1a00"`
	MinAge          *int     `json:"min_age" example:"3" minimum:"2" maximum:"10"`
	MaxAge          *int     `json:"max_age" example:"5" minimum:"2" maximum:"10"`
	DurationMinutes *int     `json:"duration_minutes" example:"10" minimum:"1" maximum:"60"`
	IsPublished     *bool    `json:"is_published" example:"true"`
}

// UpdateActivity godoc swagger
// @Summary updates an activity partially, including publishing or unpublishing it
// @Description - only the fields present in the body change; omitted or null fields are kept
// @Description - same rules as create; titles and descriptions cannot be emptied, main_idea_* can;
// @Description   the resulting age range must stay valid (422)
// @Description - goal_ids, when sent, replaces the whole list and must hold 1 to 5 active goal ids
// @Description - send {"is_published": true} to publish, false to hide it from the app
// @Description - photo_id "" removes the picture
// @Tags admin
// @Security AdminKey
// @Accept json
// @Produce json
// @Param id path string true "activity id (UUID)"
// @Param body body UpdateActivityRequest true "fields to change"
// @Success 200 {object} rest.R{data=rest.activityView}
// @Failure 400 {object} rest.BadRequestResponse
// @Failure 401 {object} rest.UnauthorizedResponse
// @Failure 404 {object} rest.NotFoundResponse
// @Failure 422 {object} rest.UnprocessableContentResponse
// @Failure 500 {object} rest.InternalServerErrorResponse
// @Router /v1/admin/activities/{id} [PATCH]
func (s *Server) UpdateActivity() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := ValidateUUID(id); err != nil {
			Return(c, nil, err)

			return
		}

		var req UpdateActivityRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			Return(c, nil, errs.Errf(errs.ErrBadRequest, "invalid JSON body: %s", err.Error()))

			return
		}

		a, err := s.activityUpdater.Execute(c.Request.Context(), id, domain.ActivityUpdate{
			TitleUz:         req.TitleUz,
			TitleRu:         req.TitleRu,
			TitleEn:         req.TitleEn,
			DescriptionUz:   req.DescriptionUz,
			DescriptionRu:   req.DescriptionRu,
			DescriptionEn:   req.DescriptionEn,
			MainIdeaUz:      req.MainIdeaUz,
			MainIdeaRu:      req.MainIdeaRu,
			MainIdeaEn:      req.MainIdeaEn,
			EasierUz:        req.EasierUz,
			EasierRu:        req.EasierRu,
			EasierEn:        req.EasierEn,
			HarderUz:        req.HarderUz,
			HarderRu:        req.HarderRu,
			HarderEn:        req.HarderEn,
			Difficulty:      req.Difficulty,
			Source:          req.Source,
			PhotoID:         req.PhotoID,
			GoalIDs:         req.GoalIDs,
			MinAge:          req.MinAge,
			MaxAge:          req.MaxAge,
			DurationMinutes: req.DurationMinutes,
			IsPublished:     req.IsPublished,
		})
		if err != nil {
			Return(c, nil, err)

			return
		}

		Return(c, toActivityView(a), nil)
	}
}

// DeleteActivity godoc swagger
// @Summary soft-deletes an activity
// @Description Sets deleted_at; the activity disappears from every list, get and recommendation.
// @Description Completions that point at it are kept.
// @Tags admin
// @Security AdminKey
// @Produce json
// @Param id path string true "activity id (UUID)"
// @Success 200 {object} rest.R
// @Failure 400 {object} rest.BadRequestResponse
// @Failure 401 {object} rest.UnauthorizedResponse
// @Failure 404 {object} rest.NotFoundResponse
// @Failure 500 {object} rest.InternalServerErrorResponse
// @Router /v1/admin/activities/{id} [DELETE]
func (s *Server) DeleteActivity() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := ValidateUUID(id); err != nil {
			Return(c, nil, err)

			return
		}

		Return(c, nil, s.activityDeleter.Execute(c.Request.Context(), id))
	}
}

type activityView struct {
	ID            string `json:"id" example:"7b0c1f1e-2d7a-4d8e-9a55-0f4a0d7f9c11"`
	TitleUz       string `json:"title_uz" example:"Rangli toshlar"`
	TitleRu       string `json:"title_ru" example:"Цветные камни"`
	TitleEn       string `json:"title_en" example:"Colourful stones"`
	DescriptionUz string `json:"description_uz"`
	DescriptionRu string `json:"description_ru"`
	DescriptionEn string `json:"description_en"`
	MainIdeaUz    string `json:"main_idea_uz"`
	MainIdeaRu    string `json:"main_idea_ru"`
	MainIdeaEn    string `json:"main_idea_en"`
	EasierUz      string `json:"easier_uz"`
	EasierRu      string `json:"easier_ru"`
	EasierEn      string `json:"easier_en"`
	HarderUz      string `json:"harder_uz"`
	HarderRu      string `json:"harder_ru"`
	HarderEn      string `json:"harder_en"`
	Difficulty    string `json:"difficulty" example:"normal" enums:"easy,normal,difficult"`
	// Source is where the activity comes from: test, admin, harvard, ai or arabboy.
	Source string `json:"source" example:"admin" enums:"test,admin,harvard,ai,arabboy"`
	// PhotoID is the activity's picture, a media id; null without one.
	PhotoID *string `json:"photo_id" example:"5d2f8a90-1c3b-4e6f-8a7d-9b0c1d2e3f4a"`
	// PhotoURL is where to load the picture from (GET, no token); null without one.
	PhotoURL *string `json:"photo_url" example:"/v1/media/5d2f8a90-1c3b-4e6f-8a7d-9b0c1d2e3f4a"`
	// photo_main_url, photo_thumb_url, photo_small_url: the sizes of the photo (GET /v1/media/{id}?size=).
	photoURLs
	GoalIDs         []string  `json:"goal_ids" example:"2b6f0cc9-0f3e-4b1a-9a7e-5d8c3e2f1a00"`
	MinAge          int       `json:"min_age" example:"3"`
	MaxAge          int       `json:"max_age" example:"5"`
	DurationMinutes int       `json:"duration_minutes" example:"10"`
	IsPublished     bool      `json:"is_published" example:"true"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type activityListView struct {
	Items  []activityView `json:"items"`
	Total  int            `json:"total" example:"42"`
	Limit  int            `json:"limit" example:"20"`
	Offset int            `json:"offset" example:"0"`
}

func toActivityView(a domain.Activity) activityView {
	return activityView{
		ID:              a.ID,
		TitleUz:         a.TitleUz,
		TitleRu:         a.TitleRu,
		TitleEn:         a.TitleEn,
		DescriptionUz:   a.DescriptionUz,
		DescriptionRu:   a.DescriptionRu,
		DescriptionEn:   a.DescriptionEn,
		MainIdeaUz:      a.MainIdeaUz,
		MainIdeaRu:      a.MainIdeaRu,
		MainIdeaEn:      a.MainIdeaEn,
		EasierUz:        a.EasierUz,
		EasierRu:        a.EasierRu,
		EasierEn:        a.EasierEn,
		HarderUz:        a.HarderUz,
		HarderRu:        a.HarderRu,
		HarderEn:        a.HarderEn,
		Difficulty:      a.Difficulty,
		Source:          a.Source,
		PhotoID:         a.PhotoID,
		PhotoURL:        photoURL(a.PhotoID),
		photoURLs:       newPhotoURLs(a.PhotoID),
		GoalIDs:         a.GoalIDs,
		MinAge:          a.MinAge,
		MaxAge:          a.MaxAge,
		DurationMinutes: a.DurationMinutes,
		IsPublished:     a.IsPublished,
		CreatedAt:       a.CreatedAt,
		UpdatedAt:       a.UpdatedAt,
	}
}
