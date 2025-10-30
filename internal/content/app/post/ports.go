package post

import (
	postdomain "blog/internal/content/domain/post"
	"context"
)

type Repository interface {
	Save(ctx context.Context, p *postdomain.Post) error
}
