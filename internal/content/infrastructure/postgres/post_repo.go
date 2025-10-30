package postgres

import (
	"blog/internal/content/app/post"
	postdomain "blog/internal/content/domain/post"
	"context"
	"database/sql"
)

type PostgresPostRepo struct{ db *sql.DB }

func NewPostgresPostRepo(db *sql.DB) *PostgresPostRepo { return &PostgresPostRepo{db: db} }

var _ post.Repository = (*PostgresPostRepo)(nil)

func (r *PostgresPostRepo) Save(ctx context.Context, p *postdomain.Post) error {
	const query = `
		INSERT INTO posts (id, title, body, likes, views, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	_, err := r.db.ExecContext(ctx, query,
		p.ID(),
		p.Title(),
		p.Body().String(),
		p.Likes().Int(),
		p.Views().Int(),
		p.CreatedAt(),
		p.UpdatedAt(),
	)
	return err
}
