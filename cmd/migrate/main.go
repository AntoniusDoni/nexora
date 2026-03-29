package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/your-org/nexora/config"
	"github.com/your-org/nexora/internal/infrastructure/database"
	"github.com/your-org/nexora/internal/infrastructure/database/migrations"
	"github.com/your-org/nexora/internal/infrastructure/database/seed"
	"github.com/your-org/nexora/internal/pkg/logger"
	"go.uber.org/zap"
)

func main() {
	if err := run(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// Parse flags
	migrateUp := flag.Bool("migrate", false, "Run database migrations")
	migrateDown := flag.Bool("migrate-down", false, "Rollback all migrations (drop all tables)")
	seedData := flag.Bool("seed", false, "Seed database with initial data")
	fresh := flag.Bool("fresh", false, "Drop all tables, re-migrate, and seed")
	flag.Parse()

	// Load config
	cfg, err := config.LoadFromEnv()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Initialize logger
	log, err := logger.New(cfg.App.Environment, cfg.App.Debug)
	if err != nil {
		return fmt.Errorf("failed to create logger: %w", err)
	}
	defer logger.Sync(log)

	// Connect to database
	db, err := database.NewDatabase(cfg.Database, log)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer func() {
		if err := database.CloseDatabase(db); err != nil {
			log.Error("Failed to close database", zap.Error(err))
		}
	}()

	fmt.Println("🚀 Nexora Database Management")
	fmt.Println("=============================")

	// Handle fresh (drop + migrate + seed)
	if *fresh {
		fmt.Println("\n⚠️  Running FRESH migration (this will DELETE all data)...")
		fmt.Print("Are you sure? (yes/no): ")
		var confirm string
		if _, err := fmt.Scanln(&confirm); err != nil {
			return fmt.Errorf("failed to read input: %w", err)
		}
		if confirm != "yes" {
			fmt.Println("Aborted.")
			return nil
		}

		fmt.Println("\n📦 Dropping all tables...")
		if err := migrations.MigrateDown(db); err != nil {
			return fmt.Errorf("migration down failed: %w", err)
		}
		fmt.Println("✅ All tables dropped")

		fmt.Println("\n📦 Running migrations...")
		if err := migrations.Migrate(db); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
		fmt.Println("✅ Migrations completed")

		fmt.Println("\n🌱 Seeding database...")
		seeder := seed.New(db)
		if err := seeder.SeedAll(); err != nil {
			return fmt.Errorf("seeding failed: %w", err)
		}

		fmt.Println("\n🎉 Fresh migration completed successfully!")
		return nil
	}

	// Handle migrate up
	if *migrateUp {
		fmt.Println("\n📦 Running migrations...")
		if err := migrations.Migrate(db); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
		fmt.Println("✅ Migrations completed successfully!")
	}

	// Handle migrate down
	if *migrateDown {
		fmt.Println("\n⚠️  Rolling back all migrations (this will DELETE all data)...")
		fmt.Print("Are you sure? (yes/no): ")
		var confirm string
		if _, err := fmt.Scanln(&confirm); err != nil {
			return fmt.Errorf("failed to read input: %w", err)
		}
		if confirm != "yes" {
			fmt.Println("Aborted.")
			return nil
		}

		if err := migrations.MigrateDown(db); err != nil {
			return fmt.Errorf("migration rollback failed: %w", err)
		}
		fmt.Println("✅ All tables dropped successfully!")
	}

	// Handle seed
	if *seedData {
		fmt.Println("\n🌱 Seeding database...")
		seeder := seed.New(db)
		if err := seeder.SeedAll(); err != nil {
			return fmt.Errorf("seeding failed: %w", err)
		}
	}

	// Show help if no flags
	if !*migrateUp && !*migrateDown && !*seedData && !*fresh {
		fmt.Println("\nUsage:")
		fmt.Println("  go run cmd/migrate/main.go [flags]")
		fmt.Println("\nFlags:")
		fmt.Println("  -migrate       Run database migrations")
		fmt.Println("  -migrate-down  Rollback all migrations (drop all tables)")
		fmt.Println("  -seed          Seed database with initial data")
		fmt.Println("  -fresh         Drop all, re-migrate, and seed (for development)")
		fmt.Println("\nExamples:")
		fmt.Println("  go run cmd/migrate/main.go -migrate")
		fmt.Println("  go run cmd/migrate/main.go -migrate -seed")
		fmt.Println("  go run cmd/migrate/main.go -fresh")
	}

	return nil
}
