package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/joho/godotenv"
	"github.com/vektah/gqlparser/v2/gqlerror"

	gql "github.com/99designs/gqlgen/graphql"

	"go-graphql-pg/internal/database"
	"go-graphql-pg/internal/graphql"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: No .env file found, relying on system environment variables.")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("CRITICAL: DATABASE_URL environment variable is not set!")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close(ctx)
	fmt.Println("✅ Connected to PostgreSQL on 5433")

	queries := database.New(conn)

	srv := handler.NewDefaultServer(graphql.NewExecutableSchema(graphql.Config{
		Resolvers: &graphql.Resolver{
			DB: queries,
		},
	}))

	srv.SetErrorPresenter(func(ctx context.Context, e error) *gqlerror.Error {
		err := gql.DefaultErrorPresenter(ctx, e)

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				err.Message = "This email is already registered."
				err.Extensions = map[string]interface{}{
					"code":  "USER_ALREADY_EXISTS",
					"field": "email",
				}
			} else {
				// Mask all other raw DB errors in production
				err.Message = "An internal database error occurred."
				err.Extensions = map[string]interface{}{
					"code": "INTERNAL_SERVER_ERROR",
				}
			}
		}
		return err
	})

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Handle("/", playground.Handler("GraphQL playground", "/query"))

	r.Handle("/query", srv)

	fmt.Println("🚀 VAPT API is live at http://localhost:8080")
	fmt.Println("📊 Open http://localhost:8080 to explore the Playground")

	log.Fatal(http.ListenAndServe(":8080", r))
}
