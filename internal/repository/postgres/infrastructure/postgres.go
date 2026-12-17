package infrastructure

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/lib/pq"
	"github.com/pressly/goose/v3"
)

// Structure, containing env variable.
// Using to make a connection string
type DBConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

func NewDBConfig() *DBConfig {
	return &DBConfig{
		Host:     getEnv("NEWSDB_HOST"),
		Port:     getEnv("NEWSDB_PORT"),
		User:     getEnv("NEWSDB_USER"),
		Password: getEnv("NEWSDB_PASSWORD"),
		DBName:   getEnv("NEWSDB_NAME"),
		SSLMode:  getEnv("NEWSDB_SSLMODE"),
	}
}

// func-helper, receive one env variable and if it's not found - complete program
func getEnv(name string) string {
	var value, ok = os.LookupEnv(name)
	if !ok {
		log.Fatal("env variable not found: " + name)
	}
	return value
}

// func-helper for migrations
func runMigrations(db *sql.DB) error {
	goose.SetDialect("postgres")
	dir := "./migration/postgres"
	if err := goose.Up(db, dir); err != nil {
		return err
	}
	log.Println("Database migrations applied successfully")
	return nil
}

func PGOpenDatabase() (*pgxpool.Pool, error) {
	var dbConfig = NewDBConfig()
	var connString = fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		dbConfig.User, dbConfig.Password, dbConfig.Host, dbConfig.Port, dbConfig.DBName, dbConfig.SSLMode,
	)
	pgxConfig, err := pgxpool.ParseConfig(connString)
	if err != nil {
		log.Fatal("failed to parse config: " + err.Error())
	}

	pgxConfig.MaxConns = 10
	pgxConfig.MinConns = 5

	pool, err := pgxpool.NewWithConfig(context.Background(), pgxConfig)
	if err != nil {
		log.Fatal("failed to create pool: " + err.Error())
	}

	// Check connection
	err = pool.Ping(context.Background())
	if err != nil {
		pool.Close()
		log.Fatal("failed to ping database: ", err.Error())
	}
	log.Print("pgx: connection established")

	// migrations (other connection because pgxtool can't apply migrations)
	db, err := sql.Open("postgres", connString)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := runMigrations(db); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}
	return pool, nil
}

func PGCloseDatabase(pool *pgxpool.Pool) {
	pool.Close()
	log.Print("connection was successfully closed")
}
