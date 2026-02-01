package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/RehanAthallahAzhar/tokohobby-analytics/internal/config"
	"github.com/RehanAthallahAzhar/tokohobby-analytics/internal/consumer"
	"github.com/RehanAthallahAzhar/tokohobby-analytics/internal/repository"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"
	log "github.com/sirupsen/logrus"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Setup logging
	setupLogging(cfg.LogLevel)

	log.WithFields(log.Fields{
		"env":           cfg.Env,
		"kafka_brokers": cfg.KafkaBrokers,
		"db_host":       cfg.DBHost,
	}).Info("Starting Analytics Service")

	// Connect to database
	db, err := connectDB(cfg)
	if err != nil {
		log.WithError(err).Fatal("Failed to connect to database")
	}
	defer db.Close()

	// Run migrations
	if err := runMigrations(db, cfg); err != nil {
		log.WithError(err).Fatal("Failed to run migrations")
	}

	// Create repository
	repo := repository.NewActivityRepository(db)

	// Create Kafka consumer
	activityConsumer := consumer.NewActivityConsumer(cfg.KafkaBrokers, repo)

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle shutdown signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log.Info("Received shutdown signal")
		cancel()
	}()

	// Start consuming
	log.Info("Analytics service is ready and consuming events")
	if err := activityConsumer.Start(ctx); err != nil {
		log.WithError(err).Error("Consumer stopped with error")
	}

	log.Info("Analytics service shutdown complete")
}

func setupLogging(level string) {
	log.SetFormatter(&log.JSONFormatter{})
	log.SetOutput(os.Stdout)

	logLevel, err := log.ParseLevel(level)
	if err != nil {
		logLevel = log.InfoLevel
	}
	log.SetLevel(logLevel)
}

func connectDB(cfg *config.Config) (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	log.Info("Connecting to database...")
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err := db.Ping(); err != nil {
		return nil, err
	}

	log.Info("Database connection established")
	return db, nil
}

func runMigrations(db *sql.DB, cfg *config.Config) error {
	driver, err := postgres.WithInstance(db, &postgres.Config{})
	if err != nil {
		return err
	}

	m, err := migrate.NewWithDatabaseInstance(
		cfg.MigrationPath,
		"postgres",
		driver,
	)
	if err != nil {
		return err
	}

	log.Info("Running database migrations...")
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return err
	}

	log.Info("Migrations completed successfully")
	return nil
}
