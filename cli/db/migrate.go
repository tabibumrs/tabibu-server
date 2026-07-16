package db

import (
	"errors"
	"fmt"

	serverconfig "github.com/tabibumrs/tabibu-server/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/spf13/cobra"
)

func migrateCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	var dbURL string
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Run database migrations",
		Long: `Run migrations after the initial schema (db schema apply) is already in
place — every subcommand shares the --db-url flag registered here.`,
	}
	cmd.PersistentFlags().StringVar(&dbURL, "db-url", "", "Postgres DSN (overrides config)")
	cmd.AddCommand(migrateUpCmd(cfgFn, &dbURL), migrateStatusCmd(cfgFn, &dbURL), migrateForceCmd(cfgFn, &dbURL))
	return cmd
}

func migrateUpCmd(cfgFn func() *serverconfig.Config, dbURL *string) *cobra.Command {
	var dryRun bool
	c := &cobra.Command{
		Use:   "up",
		Short: "Apply all pending migrations",
		Long: `Apply all pending UP migrations from the embedded migrations directory.

The default database URL comes from tabibu.toml / DB_URL. Use --db-url to
target a different Postgres instance. Refuses to run if the database is
in a dirty state (a previous migration failed partway) — resolve that
with migrate force first.`,
		Example: `  tabibu db migrate up
  tabibu db migrate up --dry-run
  tabibu db migrate up --db-url postgres://localhost:5432/tabibu`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			url := resolveDBURL(*dbURL, cfgFn)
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
	c.Flags().BoolVar(&dryRun, "dry-run", false, "show pending migrations without applying them")
	return c
}

func migrateStatusCmd(cfgFn func() *serverconfig.Config, dbURL *string) *cobra.Command {
	c := &cobra.Command{
		Use:   "status",
		Short: "Show applied and pending migrations",
		Long:  `Show the currently applied migration version, and whether the database is in a dirty state (a prior migration failed partway through).`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			url := resolveDBURL(*dbURL, cfgFn)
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
	return c
}

func migrateForceCmd(cfgFn func() *serverconfig.Config, dbURL *string) *cobra.Command {
	c := &cobra.Command{
		Use:   "force VERSION",
		Short: "Force the migration version, clearing a dirty state",
		Long: `Mark a specific migration version as applied without running it.
Use this to recover from a dirty database state left by a failed migration —
force never runs any migration SQL, it only rewrites golang-migrate's own
version-tracking row.`,
		Example: `  tabibu db migrate force 1 --db-url postgres://localhost:5432/tabibu
  tabibu db migrate up --db-url postgres://localhost:5432/tabibu`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			url := resolveDBURL(*dbURL, cfgFn)
			if url == "" {
				return fmt.Errorf("no database URL — set database.url in tabibu.toml or pass --db-url")
			}
			var version int
			if _, err := fmt.Sscanf(args[0], "%d", &version); err != nil {
				return fmt.Errorf("migrate force: version must be an integer, got %q", args[0])
			}
			m, err := newMigrator(url)
			if err != nil {
				return fmt.Errorf("migrate force: init: %w", err)
			}
			defer m.Close()
			if err := m.Force(version); err != nil {
				return fmt.Errorf("migrate force: %w", err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "✓  Forced version to %d (dirty flag cleared). Run 'migrate up' to apply pending migrations.\n", version)
			return nil
		},
	}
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
