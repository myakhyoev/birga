package domain

import "time"

// A completion's star rating goes from MinRating to MaxRating in half-star steps
// (activity_completions_rating_chk).
const (
	MinRating = 1.0
	MaxRating = 5.0
)

// MaxRatingSearchLength caps the ratings search text, counted in characters.
const MaxRatingSearchLength = 100

// ValidRating reports whether r is 1, 1.5, 2 ... 4.5 or 5.
func ValidRating(r float64) bool {
	halves := r * 2 //nolint:mnd // half-star steps

	return r >= MinRating && r <= MaxRating && halves == float64(int(halves))
}

// Rating is the stars a caregiver gave an activity they finished.
type Rating struct {
	CompletionID    string
	Rating          float64
	ActivityID      string
	ActivityTitleUz string
	ActivityTitleRu string
	ActivityTitleEn string
	// UserID, UserName and Username are nil when the user was deleted.
	UserID      *string
	UserName    *string
	Username    *string
	CompletedOn time.Time // a date: midnight UTC of the local day
	RatedAt     time.Time
}

// RatingFilter narrows a ratings listing. Zero values mean "no filter".
type RatingFilter struct {
	ActivityID string
	// Search matches ratings whose activity title (any language), user name or username contains
	// it, ignoring case.
	Search string
	Limit  int
	Offset int
}

// RatingSummary sums up the ratings of one activity.
type RatingSummary struct {
	Average float64 // rounded to two decimals
	Count   int
}
