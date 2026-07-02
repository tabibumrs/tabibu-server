package db

import (
	"errors"
	"fmt"

	serverconfig "github.com/Nexus-Labs-254/Tabibu-Server/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/spf13/cobra"
)

func migrateCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Run database migrations",
	}
	cmd.AddCommand(migrateUpCmd(cfgFn), migrateStatusCmd(cfgFn))
	return cmd
}

func migrateUpCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	var dbURL string
	var dryRun bool
	c := &cobra.Command{
		Use:   "up",
		Short: "Apply all pending migrations",
		Long: `Apply all pending UP migrations from the embedded migrations directory.

The default database URL comes from tabibu.toml / DB_URL. Use --db-url to
target a different Postgres instance.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			url := resolveDBURL(dbURL, cfgFn)
			if url == "" {
				return fmt.Errorf("no database URL — set database.url in tabibu.toml or pass --db-url")
			}

			m, err := newMigrator(url)
			if err != nil {
				return fmt.Errorf("migrate up: init: %w", err)
			}
			defer m.Close()

			if dryRun {
				v, dirty, err := m.Version()
				if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
					return fmt.Errorf("migrate up --dry-run: version: %w", err)
				}
				if dirty {
					fmt.Fprintln(cmd.OutOrStdout(), "⚠  Database is in a dirty state — resolve before migrating.")
					return nil
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Current version: %d\n", v)
				fmt.Fprintln(cmd.OutOrStdout(), "(dry-run) Pending migrations would be applied but no changes were made.")
				return nil
			}

			if err := m.Up(); err != nil {
				if errors.Is(err, migrate.ErrNoChange) {
					fmt.Fprintln(cmd.OutOrStdout(), "✓  Already up to date — no migrations to apply.")
					return nil
				}
				return fmt.Errorf("migrate up: %w", err)
			}
			v, _, _ := m.Version()
			fmt.Fprintf(cmd.OutOrStdout(), "✓  Migrations applied. Current version: %d\n", v)
			return nil
		},
	}
	c.Flags().StringVar(&dbURL, "db-url", "", "Postgres DSN (overrides config)")
	c.Flags().BoolVar(&dryRun, "dry-run", false, "show pending migrations without applying them")
	return c
}

func migrateStatusCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	var dbURL string
	c := &cobra.Command{
		Use:   "status",
		Short: "Show applied and pending migrations",
		RunE: func(cmd *cobra.Command, _ []string) error {
			url := resolveDBURL(dbURL, cfgFn)
			if url == "" {
				return fmt.Errorf("no database URL — set database.url in tabibu.toml or pass --db-url")
			}

			m, err := newMigrator(url)
			if err != nil {
				return fmt.Errorf("migrate status: init: %w", err)
			}
			defer m.Close()

			v, dirty, err := m.Version()
			if errors.Is(err, migrate.ErrNilVersion) {
				fmt.Fprintln(cmd.OutOrStdout(), "No migrations applied yet.")
				return nil
			}
			if err != nil {
				return fmt.Errorf("migrate status: version: %w", err)
			}
			dirtyTag := ""
			if dirty {
				dirtyTag = " ⚠ DIRTY"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Applied version: %d%s\n", v, dirtyTag)
			return nil
		},
	}
	c.Flags().StringVar(&dbURL, "db-url", "", "Postgres DSN (overrides config)")
	return c
}

// newMigrator creates a golang-migrate instance backed by the embedded
// migrations FS and the provided Postgres DSN.
func newMigrator(dbURL string) (*migrate.Migrate, error) {
	src, err := iofs.New(migrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("open embedded migrations: %w", err)
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, dbURL)
	if err != nil {
		return nil, fmt.Errorf("create migrator: %w", err)
	}
	return m, nil
}

// runMigrate applies exactly `steps` UP migrations (used by schema apply to
// run only migration 000001 on a fresh database).
func runMigrate(dbURL string, steps int) error {
	m, err := newMigrator(dbURL)
	if err != nil {
		return err
	}
	defer m.Close()
	if err := m.Steps(steps); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}
