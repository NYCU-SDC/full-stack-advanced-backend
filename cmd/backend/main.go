package main

import (
	"context"
	"errors"
	"fmt"
	"time"
	"todo-list/internal/todo"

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
	t, err := todoService.Create(context.Background(), "Buy groceries", "Milk, Bread, Eggs", time.Now().Add(24*time.Hour))
	if err != nil {
		panic(err)
	}
	fmt.Printf("Created todo: %+v\n", t)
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
