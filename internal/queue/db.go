package queue

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"fmt"
	"os"
)

type PostgresDB struct {
	//ConnectionString string
	Pool *pgxpool.Pool
}

func NewPostgresDB() *PostgresDB {
	if err := godotenv.Load(); err != nil {
		fmt.Printf("Error loading .env file: %v\n, using os env vars instead", err)
	}

	user := os.Getenv("POSTGRES_USER")
	password := os.Getenv("POSTGRES_PASSWORD")
	host := os.Getenv("POSTGRES_HOST")
	port := os.Getenv("POSTGRES_PORT")
	dbname := os.Getenv("POSTGRES_DB")

	connStr := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", user, password, host, port, dbname)

	dbpool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		fmt.Printf("Unable to connect to database: %v\n", err)
		os.Exit(1)
	}

	return &PostgresDB{
		Pool: dbpool,
	}
}

func (db *PostgresDB) Enqueue(ctx context.Context, job Job) error {
	// Implement the logic to enqueue a job into the PostgreSQL database
	return nil
}

func (db *PostgresDB) Claim(ctx context.Context) ([]Job, error) {
	// Implement the logic to claim jobs from the PostgreSQL database
	return nil, nil
}

func (db *PostgresDB) Clean(ctx context.Context) error {
	// Implement the logic to clean up finished or dead jobs from the PostgreSQL database
	return nil
}

func (db *PostgresDB) Reclaim(ctx context.Context) error {
	// Implement the logic to reclaim jobs that have exceeded their lease deadline
	return nil
}
