package resolvers

import "blog/internal/content/app/post"

//go:generate go run github.com/99designs/gqlgen generate

type Resolver struct {
	PostSvc *post.Service
}
