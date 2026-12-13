package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: .env file not found: %v", err)
	}

	var (
		databaseURL    = getEnv("DATABASE_URL", "host=localhost port=5432 user=postgres password=sveta123 dbname=Good sslmode=disable")
		migrationsPath = getEnv("MIGRATIONS_PATH", "./migrations")
		command        = flag.String("command", "up", "Migration command: up, down, drop, version")
		steps          = flag.Int("steps", 0, "Number of migrations to apply (used with 'down' command)")
	)
	flag.Parse()

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		log.Fatal("Failed to create postgres driver:", err)
	}

	fileSource, err := (&file.File{}).Open(migrationsPath)
	if err != nil {
		log.Fatal("Failed to open migration source:", err)
	}

	m, err := migrate.NewWithInstance(
		"file://"+migrationsPath,
		fileSource,
		"postgres",
		driver,
	)
	if err != nil {
		log.Fatal("Failed to create migrate instance:", err)
	}
	defer m.Close()

	switch *command {
	case "up":
		if *steps == 0 {
			fmt.Println("Applying all migrations...")
			err = m.Up()
		} else {
			fmt.Printf("Applying %d migrations...\n", *steps)
			err = m.Steps(*steps)
		}
	case "down":
		if *steps == 0 {
			fmt.Println("Rolling back all migrations...")
			err = m.Down()
		} else {
			fmt.Printf("Rolling back %d migrations...\n", *steps)
			err = m.Steps(-*steps)
		}
	case "drop":
		fmt.Println("Dropping all migrations...")
		err = m.Drop()
	case "version":
		version, dirty, errVersion := m.Version()
		if errVersion != nil {
			log.Fatal("Failed to get migration version:", errVersion)
		}
		fmt.Printf("Current migration version: %d, Dirty: %t\n", version, dirty)
	default:
		log.Fatalf("Unknown command: %s. Use 'up', 'down', 'drop', or 'version'", *command)
	}

	if err != nil {
		if err == migrate.ErrNoChange {
			fmt.Println("No changes to apply.")
		} else {
			log.Fatal("Migration failed:", err)
		}
	} else {
		fmt.Println("Migration completed successfully!")
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
