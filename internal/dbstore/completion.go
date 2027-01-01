package dbstore

import (
	"context"
	"time"

	pgx "github.com/jackc/pgx/v5"
	"go.uber.org/zap"

	"gitlab.com/loyihalar/birga/backend/internal/domain"
	"gitlab.com/loyihalar/birga/backend/internal/errs"
	"gitlab.com/loyihalar/birga/backend/pkg/logger"
)

type completionRepo struct {
	store sqlClientProvider
}

type dbCompletion struct {
	ID          string    `db:"id"`
	ChildID     string    `db:"child_id"`
	ActivityID  string    `db:"activity_id"`
	UserID      *string   `db:"user_id"`
	CompletedOn time.Time `db:"completed_on"`
	Note        *string   `db:"note"`
	Rating      *float64  `db:"rating"`
	CreatedAt   time.Time `db:"created_at"`
}

const completionColumns = `id, child_id, activity_id, user_id, completed_on, note, rating::float8 AS rating, created_at`

// Create records a completion. If the child already did this activity on that day, the existing row
// is returned, with its note and rating each replaced when set in c, and created reports false.
func (r *completionRepo) Create(ctx context.Context, c domain.Completion) (domain.Completion, bool, error) {
	l := logger.FromCtx(ctx, "completionRepo.Create").With(zap.String("child_id", c.ChildID))

	q := `
		INSERT INTO activity_completions (child_id, activity_id, user_id, completed_on, note, rating, rated_at)
		VALUES ($1, $2, $3, $4, $5, $6, CASE WHEN $6::numeric IS NOT NULL THEN NOW() END)
		ON CONFLICT (child_id, activity_id, completed_on)
		DO UPDATE SET note = COALESCE(EXCLUDED.note, activity_completions.note),
			rating = COALESCE(EXCLUDED.rating, activity_completions.rating),
			rated_at = COALESCE(EXCLUDED.rated_at, activity_completions.rated_at)
		RETURNING ` + completionColumns + `, (xmax = 0) AS created`

	var (
		row     dbCompletion
		created bool
	)

	err := r.store.sqlClientByCtx(ctx).QueryRow(ctx, q,
		c.ChildID, c.ActivityID, c.UserID, c.CompletedOn.Format(time.DateOnly), c.Note, c.Rating,
	).Scan(&row.ID, &row.ChildID, &row.ActivityID, &row.UserID, &row.CompletedOn, &row.Note, &row.Rating,
		&row.CreatedAt, &created)
	if err != nil {
		l.Error("sqlClient.QueryRow", zap.Error(err))

		return domain.Completion{}, false, errs.Errf(errs.ErrInternal, "%s", err.Error())
	}

	return row.toDomain(), created, nil
}

// List returns one page of a child's completions, newest first, and the total count.
func (r *completionRepo) List(ctx context.Context, f domain.CompletionFilter) ([]domain.Completion, int, error) {
	l := logger.FromCtx(ctx, "completionRepo.List").With(zap.String("child_id", f.ChildID))

	sqlClient := r.store.sqlClientByCtx(ctx)

	var total int
	if err := sqlClient.QueryRow(ctx,
		`SELECT COUNT(*) FROM activity_completions WHERE child_id = $1`, f.ChildID).Scan(&total); err != nil {
		l.Error("sqlClient.QueryRow", zap.Error(err))

		return nil, 0, errs.Errf(errs.ErrInternal, "%s", err.Error())
	}

	rows, err := sqlClient.Query(ctx, `SELECT `+completionColumns+` FROM activity_completions
		WHERE child_id = $1 ORDER BY completed_on DESC, created_at DESC, id LIMIT $2 OFFSET $3`,
		f.ChildID, f.Limit, f.Offset)
	if err != nil {
		l.Error("sqlClient.Query", zap.Error(err))

		return nil, 0, errs.Errf(errs.ErrInternal, "%s", err.Error())
	}

	dbRows, err := pgx.CollectRows(rows, pgx.RowToStructByName[dbCompletion])
	if err != nil {
		l.Error("pgx.CollectRows", zap.Error(err))

		return nil, 0, errs.Errf(errs.ErrInternal, "%s", err.Error())
	}

	out := make([]domain.Completion, 0, len(dbRows))
	for i := range dbRows {
		out = append(out, dbRows[i].toDomain())
	}

	return out, total, nil
}

func (c dbCompletion) toDomain() domain.Completion {
	return domain.Completion{
		ID:          c.ID,
		ChildID:     c.ChildID,
		ActivityID:  c.ActivityID,
		UserID:      c.UserID,
		CompletedOn: c.CompletedOn,
		Note:        c.Note,
		Rating:      c.Rating,
		CreatedAt:   c.CreatedAt,
	}
}

// CountBetween counts the child's completions on the local days from..to, inclusive.
func (r *completionRepo) CountBetween(ctx context.Context, childID string, from, to time.Time) (int, error) {
	l := logger.FromCtx(ctx, "completionRepo.CountBetween").With(zap.String("child_id", childID))

	var n int
	if err := r.store.sqlClientByCtx(ctx).QueryRow(ctx,
		`SELECT COUNT(*) FROM activity_completions WHERE child_id = $1 AND completed_on BETWEEN $2 AND $3`,
		childID, from.Format(time.DateOnly), to.Format(time.DateOnly)).Scan(&n); err != nil {
		l.Error("sqlClient.QueryRow", zap.Error(err))

		return 0, errs.Errf(errs.ErrInternal, "%s", err.Error())
	}

	return n, nil
}
