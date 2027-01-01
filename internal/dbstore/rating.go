package dbstore

import (
	"context"
	"strconv"
	"time"

	pgx "github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"gitlab.com/loyihalar/birga/backend/internal/domain"
	"gitlab.com/loyihalar/birga/backend/internal/errs"
	"gitlab.com/loyihalar/birga/backend/pkg/logger"
)

type dbRating struct {
	ID              string    `db:"id"`
	Rating          float64   `db:"rating"`
	ActivityID      string    `db:"activity_id"`
	ActivityTitleUz string    `db:"activity_title_uz"`
	ActivityTitleRu string    `db:"activity_title_ru"`
	ActivityTitleEn string    `db:"activity_title_en"`
	UserID          *string   `db:"user_id"`
	UserName        *string   `db:"user_name"`
	Username        *string   `db:"username"`
	CompletedOn     time.Time `db:"completed_on"`
	RatedAt         time.Time `db:"rated_at"`
}

// Ratings returns one page of the rated completions matching f, newest rating first, and the total
// number of matches. Ratings of deleted activities stay listed; a deleted user comes back as nil.
func (r *completionRepo) Ratings(ctx context.Context, f domain.RatingFilter) ([]domain.Rating, int, error) {
	l := logger.FromCtx(ctx, "completionRepo.Ratings")
	sqlClient := r.store.sqlClientByCtx(ctx)

	var (
		args []any
		from = ` FROM activity_completions c
			JOIN activities a ON a.id = c.activity_id
			LEFT JOIN users u ON u.id = c.user_id AND u.deleted_at IS NULL
			WHERE c.rating IS NOT NULL`
	)

	if f.ActivityID != "" {
		args = append(args, f.ActivityID)
		from += ` AND c.activity_id = $` + strconv.Itoa(len(args)) + `::uuid`
	}

	if f.Search != "" {
		args = append(args, "%"+likeEscaper.Replace(f.Search)+"%")
		n := strconv.Itoa(len(args))
		from += ` AND (a.title_uz ILIKE $` + n + ` OR a.title_ru ILIKE $` + n + ` OR a.title_en ILIKE $` + n +
			` OR u.name ILIKE $` + n + ` OR u.username ILIKE $` + n + `)`
	}

	var total int
	if err := sqlClient.QueryRow(ctx, `SELECT COUNT(*)`+from, args...).Scan(&total); err != nil {
		l.Error("sqlClient.QueryRow", zap.Error(err))

		return nil, 0, errs.Errf(errs.ErrInternal, "%s", err.Error())
	}

	rows, err := sqlClient.Query(ctx, `SELECT c.id, c.rating::float8 AS rating, c.activity_id,
			a.title_uz AS activity_title_uz, a.title_ru AS activity_title_ru, a.title_en AS activity_title_en,
			u.id AS user_id, u.name AS user_name, u.username, c.completed_on, c.rated_at`+from+
		` ORDER BY c.rated_at DESC, c.id LIMIT $`+strconv.Itoa(len(args)+1)+` OFFSET $`+strconv.Itoa(len(args)+2), //nolint:mnd
		append(args, f.Limit, f.Offset)...)
	if err != nil {
		l.Error("sqlClient.Query", zap.Error(err))

		return nil, 0, errs.Errf(errs.ErrInternal, "%s", err.Error())
	}

	dbRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[dbRating])
	if err != nil {
		l.Error("pgx.CollectRows", zap.Error(err))

		return nil, 0, errs.Errf(errs.ErrInternal, "%s", err.Error())
	}

	out := make([]domain.Rating, 0, len(dbRows))
	for _, d := range dbRows {
		out = append(out, domain.Rating{
			CompletionID: d.ID, Rating: d.Rating, ActivityID: d.ActivityID,
			ActivityTitleUz: d.ActivityTitleUz, ActivityTitleRu: d.ActivityTitleRu, ActivityTitleEn: d.ActivityTitleEn,
			UserID: d.UserID, UserName: d.UserName, Username: d.Username,
			CompletedOn: d.CompletedOn, RatedAt: d.RatedAt,
		})
	}

	return out, total, nil
}

// RatingSummaries returns the average and number of ratings of each given activity, by activity id.
// An activity without ratings is not in the map.
func (r *completionRepo) RatingSummaries(ctx context.Context, activityIDs []string) (map[string]domain.RatingSummary, error) {
	l := logger.FromCtx(ctx, "completionRepo.RatingSummaries")

	rows, err := r.store.sqlClientByCtx(ctx).Query(ctx, `
		SELECT activity_id::text, ROUND(AVG(rating), 2)::float8, COUNT(*) FROM activity_completions
		WHERE activity_id = ANY($1::uuid[]) AND rating IS NOT NULL GROUP BY activity_id`, activityIDs)
	if err != nil {
		l.Error("sqlClient.Query", zap.Error(err))

		return nil, errs.Errf(errs.ErrInternal, "%s", err.Error())
	}

	var (
		id  string
		s   domain.RatingSummary
		out = make(map[string]domain.RatingSummary, len(activityIDs))
	)

	if _, err := pgx.ForEachRow(rows, []any{&id, &s.Average, &s.Count}, func() error {
		out[id] = s

		return nil
	}); err != nil {
		l.Error("pgx.ForEachRow", zap.Error(err))

		return nil, errs.Errf(errs.ErrInternal, "%s", err.Error())
	}

	return out, nil
}
