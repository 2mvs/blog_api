package database

import (
	"fmt"
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx" // driver pgx pour migrate
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/2mvs/blog_api/migrations"
)

// RunMigrations applique les migrations depuis le dossier embarqué.
// Utilise la source iofs pour que les fichiers soient intégrés au binaire.

func RunMigrations(dbURL string, log *slog.Logger) error {
	//
	source, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("failed to create iofs source: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", source, dbURL)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migration failed: %w", err)
	}

	log.Info("migration applied successfully")
	return nil
}
