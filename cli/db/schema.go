package db

import (
	"database/sql"
	"fmt"

	serverconfig "github.com/tabibumrs/tabibu-server/config"
	_ "github.com/jackc/pgx/v5/stdlib" // pgx stdlib driver registered as "pgx"
	"github.com/spf13/cobra"
)

func schemaCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "schema",
		Short: "Schema management — apply or check the initial database schema",
		Long: `Apply or check the very first migration (000001) against an empty
Postgres database — the one-time step before db migrate up starts
applying anything released after it.`,
	}
	cmd.AddCommand(schemaApplyCmd(cfgFn), schemaStatusCmd(cfgFn))
	return cmd
}

func schemaApplyCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	var dbURL string
	c := &cobra.Command{
		Use:   "apply",
		Short: "Apply migration 000001 (initial schema) to an empty Postgres database",
		Long: `Apply the initial schema to a fresh Postgres database.

The default database URL comes from tabibu.toml (database.url / DB_URL env var).
Use --db-url to target a different Postgres instance, e.g. when bootstrapping
a new hospital instance before tabibu.toml is configured.

On Docker: the initdb script (docker-entrypoint-initdb.d) handles this
automatically. This command is for bare-metal / VM installs.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			url := resolveDBURL(dbURL, cfgFn)
			if url == "" {
				return fmt.Errorf("no database URL — set database.url in tabibu.toml or pass --db-url")
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Applying initial schema (migration 000001)...")
			if err := runMigrate(url, 1); err != nil {
				return fmt.Errorf("schema apply: %w", err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Schema applied successfully.")
			return nil
		},
	}
	c.Flags().StringVar(&dbURL, "db-url", "", "Postgres DSN (overrides config)")
	return c
}

func schemaStatusCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	var dbURL string
	c := &cobra.Command{
		Use:   "status",
		Short: "Check whether the Tabibu schema has been applied",
		Long: `Check for a handful of anchor tables (patients, persons, concepts,
role_privileges) known to only exist once the initial schema has been
applied — a lightweight presence check, not a full schema-correctness
validation.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			url := resolveDBURL(dbURL, cfgFn)
			if url == "" {
				return fmt.Errorf("no database URL — set database.url in tabibu.toml or pass --db-url")
			}

			db, err := sql.Open("pgx", url)
			if err != nil {
				return fmt.Errorf("schema status: open connection: %w", err)
			}
			defer db.Close()

			// Check for a few anchor tables from the schema.
			tables := []string{"patients", "persons", "concepts", "role_privileges"}
			missing := []string{}
			for _, t := range tables {
				var exists bool
				row := db.QueryRow(
					`SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema='public' AND table_name=$1)`,
					t,
				)
				if err := row.Scan(&exists); err != nil || !exists {
					missing = append(missing, t)
				}
			}

			if len(missing) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "✓  Schema is present (all anchor tables found).")
			} else {
				fmt.Fprintf(cmd.OutOrStdout(), "✗  Schema not applied — missing tables: %v\n", missing)
				fmt.Fprintln(cmd.OutOrStdout(), "   Run: tabibu db schema apply")
			}
			return nil
		},
	}
	c.Flags().StringVar(&dbURL, "db-url", "", "Postgres DSN (overrides config)")
	return c
}
