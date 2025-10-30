package main

import (
	"blog/internal/content/app/post"
	"blog/internal/content/infrastructure/postgres"
	"blog/internal/interfaces/graph"
	"blog/internal/interfaces/graph/resolvers"
	db "blog/internal/platform/postgres"
	"blog/internal/platform/postgres/migrations"
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/lru"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/vektah/gqlparser/v2/ast"
)

const defaultPort = "8080"

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}
	// 1) DB-Verbindung bauen
	pgDB, err := db.Open()
	if err != nil {
		panic("failed to connect to db")
	}
	err = db.MigrateFS(pgDB, migrations.FS, ".")
	if err != nil {
		panic("failed to migrate database")
	}

	// 2) Infra-Repo bauen
	postRepo := postgres.NewPostgresPostRepo(pgDB)

	// 3) Use-Case bauen
	postsvc := post.NewPostService(postRepo)

	// 4) Resolver mit UC injizieren
	res := &resolvers.Resolver{
		PostSvc: postsvc,
	}

	srv := handler.New(graph.NewExecutableSchema(graph.Config{Resolvers: res}))

	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.GET{})
	srv.AddTransport(transport.POST{})

	srv.SetQueryCache(lru.New[*ast.QueryDocument](1000))

	srv.Use(extension.Introspection{})
	srv.Use(extension.AutomaticPersistedQuery{
		Cache: lru.New[string](100),
	})

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	log.Printf("connect to http://localhost:%s/ for GraphQL playground", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
