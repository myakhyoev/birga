package ratinglister

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"gitlab.com/loyihalar/birga/backend/internal/domain"
	"gitlab.com/loyihalar/birga/backend/internal/errs"
	"gitlab.com/loyihalar/birga/backend/pkg/logger"
)

type ratingRepo interface {
	Ratings(ctx context.Context, f domain.RatingFilter) ([]domain.Rating, int, error)
	RatingSummaries(ctx context.Context, activityIDs []string) (map[string]domain.RatingSummary, error)
}

// UseCase shows the admin the stars caregivers gave to the activities they finished.
type UseCase struct {
	l    logger.Logger
	repo ratingRepo
}

// New creates a new rating lister use case.
func New(l logger.Logger, repo ratingRepo) *UseCase {
	return &UseCase{l: l, repo: repo}
}

// Execute returns a page of ratings, newest first, and the total number of matches.
func (uc *UseCase) Execute(ctx context.Context, f domain.RatingFilter) ([]domain.Rating, int, error) {
	f.Search = strings.TrimSpace(f.Search)

	if utf8.RuneCountInString(f.Search) > domain.MaxRatingSearchLength {
		return nil, 0, errs.Errf(errs.ErrValidation, "q must be at most %d characters", domain.MaxRatingSearchLength)
	}

	if f.ActivityID != "" && uuid.Validate(f.ActivityID) != nil {
		return nil, 0, errs.Errf(errs.ErrValidation, "activity_id must be an activity id (UUID), got %q", f.ActivityID)
	}

	return uc.repo.Ratings(ctx, f)
}

// Summaries returns the average and number of ratings by activity id; activities without ratings
// are not in the map.
func (uc *UseCase) Summaries(ctx context.Context, activityIDs []string) (map[string]domain.RatingSummary, error) {
	if len(activityIDs) == 0 {
		return map[string]domain.RatingSummary{}, nil
	}

	return uc.repo.RatingSummaries(ctx, activityIDs)
}
