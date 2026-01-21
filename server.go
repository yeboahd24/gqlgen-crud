package main

import (
	"log"
	"net/http"
	"os"

	"github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/joho/godotenv"
	"github.com/yeboahd24/gqlgen-crud/database"
	"github.com/yeboahd24/gqlgen-crud/graph"
	"github.com/yeboahd24/gqlgen-crud/graph/generated"
	"github.com/yeboahd24/gqlgen-crud/models"
)

const defaultPort = "8080"

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	dbConfig := database.Load()
	config, err := database.NewConnection(dbConfig)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	// Initialize repository
	bookRepo := models.NewBookRepository(config)

	// Initialize resolver
	resolver := &graph.Resolver{
		BookRepo: bookRepo,
	}

	srv := handler.NewDefaultServer(generated.NewExecutableSchema(generated.Config{Resolvers: resolver}))

	http.Handle("/", playground.Handler("GraphQL playground", "/query"))
	http.Handle("/query", srv)

	log.Printf("Connect to http://localhost:%s/ for GraphQL playground", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
