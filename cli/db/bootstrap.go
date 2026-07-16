package db

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"io"

	serverconfig "github.com/tabibumrs/tabibu-server/config"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/spf13/cobra"
	"golang.org/x/crypto/bcrypt"
)

const systemUserID = "00000000-0000-0000-0000-000000000000"

func bootstrapCmd(cfgFn func() *serverconfig.Config) *cobra.Command {
	var dbURL string
	c := &cobra.Command{
		Use:   "bootstrap",
		Short: "Seed the Administration role, department, and system user",
		Long: `Idempotently creates the four rows every Tabibu instance needs before
the server can start:

  - Administration role       (roles,       id=1)
  - Administration department (departments, id=1)
  - System person             (persons,     id=00000000-0000-0000-0000-000000000000)
  - System user               (users,       id=00000000-0000-0000-0000-000000000000)

Safe to run multiple times — existing rows are never modified. tabibu
api-key create already calls this automatically, so most installs never
need to run it directly — it's here for cases where you want the seed
rows in place before generating a key (e.g. scripting a full install).`,
		Example: `  tabibu db bootstrap
  tabibu db bootstrap --db-url postgres://localhost:5432/tabibu`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			url := resolveDBURL(dbURL, cfgFn)
			if url == "" {
				return fmt.Errorf("no database URL — set database.url in tabibu.toml or pass --db-url")
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Bootstrapping system prerequisites...")
			if err := EnsureBootstrap(url, cmd.OutOrStdout()); err != nil {
				return fmt.Errorf("db bootstrap: %w", err)
			}
			fmt.Fprintln(cmd.OutOrStdout(), "Done.")
			return nil
		},
	}
	c.Flags().StringVar(&dbURL, "db-url", "", "Postgres DSN (overrides config)")
	return c
}

// EnsureBootstrap idempotently creates the minimum seed rows every Tabibu
// instance needs before the server can start:
//
//   - "Administration" role      (roles.name UNIQUE — ON CONFLICT DO NOTHING)
//   - "Administration" department (departments.code UNIQUE — ON CONFLICT DO NOTHING)
//   - system person              (persons.id = 00000000-… — ON CONFLICT DO NOTHING)
//   - system user                (users.id  = 00000000-… — ON CONFLICT DO NOTHING)
//
// Safe to call on every `tabibu api-key create` invocation.
func EnsureBootstrap(dbURL string, out io.Writer) error {
	db, err := sql.Open("pgx", dbURL)
	if err != nil {
		return fmt.Errorf("bootstrap: open connection: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return fmt.Errorf("bootstrap: ping database: %w", err)
	}

	roleID, err := ensureAdminRole(db, out)
	if err != nil {
		return err
	}

	deptID, err := ensureAdminDepartment(db, out)
	if err != nil {
		return err
	}

	if err := ensureSystemPerson(db, out); err != nil {
		return err
	}

	if err := ensureSystemUser(db, out, roleID, deptID); err != nil {
		return err
	}

	return nil
}

func ensureAdminRole(db *sql.DB, out io.Writer) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO roles (name, role_group, description)
		 VALUES ('Administration', 'admin', 'System administration role')
		 ON CONFLICT (name) DO NOTHING`,
	)
	if err != nil {
		return 0, fmt.Errorf("bootstrap: ensure admin role: %w", err)
	}

	var id int64
	if err := db.QueryRow(`SELECT id FROM roles WHERE name = 'Administration'`).Scan(&id); err != nil {
		return 0, fmt.Errorf("bootstrap: read admin role id: %w", err)
	}

	n, _ := res.RowsAffected()
	if n > 0 {
		fmt.Fprintf(out, "  ✓  Administration role    (id=%d) — created\n", id)
	} else {
		fmt.Fprintf(out, "  ✓  Administration role    (id=%d) — already exists\n", id)
	}
	return id, nil
}

func ensureAdminDepartment(db *sql.DB, out io.Writer) (int64, error) {
	res, err := db.Exec(
		`INSERT INTO departments (name, code, department_group, is_active)
		 VALUES ('Administration', 'ADMIN', 'admin', true)
		 ON CONFLICT (code) DO NOTHING`,
	)
	if err != nil {
		return 0, fmt.Errorf("bootstrap: ensure admin department: %w", err)
	}

	var id int64
	if err := db.QueryRow(`SELECT id FROM departments WHERE code = 'ADMIN'`).Scan(&id); err != nil {
		return 0, fmt.Errorf("bootstrap: read admin department id: %w", err)
	}

	n, _ := res.RowsAffected()
	if n > 0 {
		fmt.Fprintf(out, "  ✓  Administration department (id=%d) — created\n", id)
	} else {
		fmt.Fprintf(out, "  ✓  Administration department (id=%d) — already exists\n", id)
	}
	return id, nil
}

func ensureSystemPerson(db *sql.DB, out io.Writer) error {
	res, err := db.Exec(
		`INSERT INTO persons (id, given_name, family_name, sex)
		 VALUES ($1, 'System', 'User', 'unknown')
		 ON CONFLICT (id) DO NOTHING`,
		systemUserID,
	)
	if err != nil {
		return fmt.Errorf("bootstrap: ensure system person: %w", err)
	}

	n, _ := res.RowsAffected()
	if n > 0 {
		fmt.Fprintf(out, "  ✓  System person (%s) — created\n", systemUserID)
	} else {
		fmt.Fprintf(out, "  ✓  System person (%s) — already exists\n", systemUserID)
	}
	return nil
}

func ensureSystemUser(db *sql.DB, out io.Writer, roleID, deptID int64) error {
	hash, err := randomBcryptHash()
	if err != nil {
		return fmt.Errorf("bootstrap: generate system user password: %w", err)
	}

	res, err := db.Exec(
		`INSERT INTO users (id, person_id, username, password_hash, role_id, is_active, department_id, created_by)
		 VALUES ($1, $1, '__system__', $2, $3, true, $4, $1)
		 ON CONFLICT (id) DO NOTHING`,
		systemUserID, hash, roleID, deptID,
	)
	if err != nil {
		return fmt.Errorf("bootstrap: ensure system user: %w", err)
	}

	n, _ := res.RowsAffected()
	if n > 0 {
		fmt.Fprintf(out, "  ✓  System user  (%s) — created\n", systemUserID)
	} else {
		fmt.Fprintf(out, "  ✓  System user  (%s) — already exists\n", systemUserID)
	}
	return nil
}

// randomBcryptHash produces a bcrypt hash of 32 random bytes.
// The system user never logs in so the plain-text value is intentionally
// discarded — it is impossible to reconstruct and therefore impossible to use
// for authentication.
func randomBcryptHash() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	h, err := bcrypt.GenerateFromPassword(buf, bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(h), nil
}
