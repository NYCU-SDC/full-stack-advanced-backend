package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"todo-list/internal"
	"todo-list/internal/todo"

	"github.com/go-playground/validator/v10"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
)

func main() {
	err := migrateDatabase()
	if err != nil {
		panic(err)
	}

	dbConn, err := pgx.Connect(context.Background(), "postgres://postgres:password@localhost:5432/postgres?sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer dbConn.Close(context.Background())

	todoQuery := todo.New(dbConn)
	todoService := todo.NewService(todoQuery)

	// Example usage of the service
	//t, err := todoService.Create(context.Background(), "Buy groceries", "Milk, Bread, Eggs", time.Now().Add(24*time.Hour))
	//if err != nil {
	//	panic(err)
	//}
	//fmt.Printf("Created todo: %+v\n", t)

	// Initialize the HTTP server and handlers here
	todoHandler := todo.NewHandler(todoService, *validator.New())

	// Register routes
	mux := http.NewServeMux()
	mux.HandleFunc("GET /todos", todoHandler.GetAll)
	mux.HandleFunc("POST /todos", todoHandler.Create)
	mux.HandleFunc("GET /todos/{id}", todoHandler.GetByID)
	mux.HandleFunc("PUT /todos/{id}", todoHandler.Update)
	mux.HandleFunc("DELETE /todos/{id}", todoHandler.Delete)

	allowOrigins := []string{"*"}
	fmt.Println("Allowed origins:", allowOrigins)

	fmt.Println("Server start listening on port: 8080")
	entryPoint := internal.RecoveryMiddleware(internal.CORSMiddleware(mux.ServeHTTP, allowOrigins))
	err = http.ListenAndServe(":8080", entryPoint)
	if err != nil {
		fmt.Println("Fail to start server:", err)
		return
	}
}

func migrateDatabase() error {
	m, err := migrate.New("file://internal/database/migrations", "postgres://postgres:password@localhost:5432/postgres?sslmode=disable")
	if err != nil {
		return err
	}

	_, dirty, err := m.Version()
	if err != nil {
		if !errors.Is(err, migrate.ErrNilVersion) {
			return err
		}
	}

	if dirty {
		return errors.New("database is in a dirty state")
	}

	err = m.Up()
	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			return nil
		}
		return err
	}

	return nil
}
