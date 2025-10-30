package post

import (
	"context"

	postdomain "blog/internal/content/domain/post"

	"github.com/google/uuid"
)

// Repository-Interface steht in ports.go (unverändert)

type Service struct {
	repo Repository
}

func NewPostService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s Service) CreatePost(ctx context.Context, title, body string) (uuid.UUID, error) {
	p, err := postdomain.NewPost(title, body)
	if err != nil {
		return uuid.Nil, err
	}
	if err := s.repo.Save(ctx, p); err != nil {
		return uuid.Nil, err
	}
	return p.ID(), nil
}
