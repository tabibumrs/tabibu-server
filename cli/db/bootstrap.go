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
		Short: "Seed reference/catalog data and the system user",
		Long: `Idempotently creates the rows every Tabibu instance needs before
the server can start:

  - Administration role            (roles,                    id=1)
  - Administration/Reception/Records/Triage departments (departments)
  - Outpatient/Inpatient visit types (visit_types)
  - Triage encounter type          (encounter_types)
  - National ID/Passport/Birth Certificate identifier types (patient_identifier_types)
  - preferred_language/occupation/marital_status person attribute types (person_attribute_types)
  - Next of Kin/Spouse/Daughter/Son/Other relationship types (relationship_types)
  - System person                  (persons, id=00000000-0000-0000-0000-000000000000)
  - System user                    (users,   id=00000000-0000-0000-0000-000000000000)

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

// EnsureBootstrap idempotently seeds reference/catalog data (roles,
// departments, visit/encounter/identifier/attribute/relationship types) plus
// the system person/user, via ON CONFLICT DO NOTHING — safe to call on every
// `tabibu api-key create`. All catalog seed data lives here, not in
// migrations (see migration 000009's comment) — migrations stay schema-only.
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

	deptID, err := ensureDepartments(db, out)
	if err != nil {
		return err
	}

	if err := ensureVisitTypes(db, out); err != nil {
		return err
	}

	if err := ensureEncounterTypes(db, out); err != nil {
		return err
	}

	if err := ensureIdentifierTypes(db, out); err != nil {
		return err
	}

	if err := ensurePersonAttributeTypes(db, out); err != nil {
		return err
	}

	if err := ensureRelationshipTypes(db, out); err != nil {
		return err
	}

	if err := ensureSystemPerson(db, out); err != nil {
		return err
	}

	if err := ensureSystemUser(db, out, roleID, deptID); err != nil {
		return err
	}

	if err := ensureInstallation(db, out); err != nil {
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

// ensureDepartments seeds starter departments; "Administration" is required
// since its id is returned for ensureSystemUser to assign the system user to.
func ensureDepartments(db *sql.DB, out io.Writer) (int64, error) {
	depts := []struct{ name, code, group string }{
		{"Administration", "ADMIN", "admin"},
		{"Reception", "RECEPTION", "clinical"},
		{"Records", "RECORDS", "clinical"},
		{"Triage", "TRIAGE", "clinical"},
	}
	var adminID int64
	for _, d := range depts {
		res, err := db.Exec(
			`INSERT INTO departments (name, code, department_group, is_active)
			 VALUES ($1, $2, $3, true)
			 ON CONFLICT (code) DO NOTHING`,
			d.name, d.code, d.group,
		)
		if err != nil {
			return 0, fmt.Errorf("bootstrap: ensure department %q: %w", d.name, err)
		}

		var id int64
		if err := db.QueryRow(`SELECT id FROM departments WHERE code = $1`, d.code).Scan(&id); err != nil {
			return 0, fmt.Errorf("bootstrap: read department id %q: %w", d.code, err)
		}

		n, _ := res.RowsAffected()
		if n > 0 {
			fmt.Fprintf(out, "  ✓  %s department (id=%d) — created\n", d.name, id)
		} else {
			fmt.Fprintf(out, "  ✓  %s department (id=%d) — already exists\n", d.name, id)
		}
		if d.code == "ADMIN" {
			adminID = id
		}
	}
	return adminID, nil
}

// ensureVisitTypes seeds visit types CreateVisit
// (modules/visits/repo/create_visit.go) defaults to when visit_type_id is
// omitted — without this seed, that default lookup fails on a fresh install.
func ensureVisitTypes(db *sql.DB, out io.Writer) error {
	types := []struct{ name, description, careSetting string }{
		{"Outpatient", "Patient treated and discharged the same day, no overnight stay", "outpatient"},
		{"Inpatient", "Patient admitted for an overnight or longer hospital stay", "inpatient"},
	}
	for _, t := range types {
		res, err := db.Exec(
			`INSERT INTO visit_types (name, description, care_setting)
			 VALUES ($1, $2, $3)
			 ON CONFLICT (name) DO NOTHING`,
			t.name, t.description, t.careSetting,
		)
		if err != nil {
			return fmt.Errorf("bootstrap: ensure visit type %q: %w", t.name, err)
		}
		n, _ := res.RowsAffected()
		if n > 0 {
			fmt.Fprintf(out, "  ✓  %s visit type — created\n", t.name)
		} else {
			fmt.Fprintf(out, "  ✓  %s visit type — already exists\n", t.name)
		}
	}
	return nil
}

// ensureEncounterTypes seeds the "Triage" encounter type — the same seed
// migration 000009 already inserts; kept here too as a bootstrap-path safety
// net (both are idempotent via ON CONFLICT, so running either or both is safe).
func ensureEncounterTypes(db *sql.DB, out io.Writer) error {
	res, err := db.Exec(
		`INSERT INTO encounter_types (name, description)
		 VALUES ('Triage', 'Nurse/clinical officer triage assessment: vitals, chief complaint, queue assignment')
		 ON CONFLICT (name) DO NOTHING`,
	)
	if err != nil {
		return fmt.Errorf("bootstrap: ensure encounter type: %w", err)
	}
	n, _ := res.RowsAffected()
	if n > 0 {
		fmt.Fprintf(out, "  ✓  Triage encounter type — created\n")
	} else {
		fmt.Fprintf(out, "  ✓  Triage encounter type — already exists\n")
	}
	return nil
}

// ensureIdentifierTypes seeds the National ID/Passport/Birth Certificate
// patient identifier types — same seed as migration 000009, kept here too
// as a bootstrap-path safety net.
func ensureIdentifierTypes(db *sql.DB, out io.Writer) error {
	types := []struct{ name, description string }{
		{"National ID", "Kenyan national identity card number"},
		{"Passport", "Passport number"},
		{"Birth Certificate", "Birth certificate number (minors)"},
	}
	for _, t := range types {
		res, err := db.Exec(
			`INSERT INTO patient_identifier_types (name, description, required)
			 VALUES ($1, $2, false)
			 ON CONFLICT (name) DO NOTHING`,
			t.name, t.description,
		)
		if err != nil {
			return fmt.Errorf("bootstrap: ensure identifier type %q: %w", t.name, err)
		}
		n, _ := res.RowsAffected()
		if n > 0 {
			fmt.Fprintf(out, "  ✓  %s identifier type — created\n", t.name)
		} else {
			fmt.Fprintf(out, "  ✓  %s identifier type — already exists\n", t.name)
		}
	}
	return nil
}

// ensurePersonAttributeTypes seeds a starter catalog; hospitals extend it
// via POST /persons/attribute-types with no code changes, since
// CreatePersonAttribute resolves any name in the catalog dynamically.
func ensurePersonAttributeTypes(db *sql.DB, out io.Writer) error {
	types := []struct {
		name, description, datatype string
		sortWeight                  int
	}{
		{"preferred_language", "Preferred language for consultations and communication", "text", 0},
		{"occupation", "Patient's occupation or profession", "text", 1},
		{"marital_status", "Patient's marital status", "text", 2},
	}
	for _, t := range types {
		res, err := db.Exec(
			`INSERT INTO person_attribute_types (name, description, datatype, sort_weight)
			 VALUES ($1, $2, $3, $4)
			 ON CONFLICT (name) DO NOTHING`,
			t.name, t.description, t.datatype, t.sortWeight,
		)
		if err != nil {
			return fmt.Errorf("bootstrap: ensure person attribute type %q: %w", t.name, err)
		}
		n, _ := res.RowsAffected()
		if n > 0 {
			fmt.Fprintf(out, "  ✓  %s attribute type — created\n", t.name)
		} else {
			fmt.Fprintf(out, "  ✓  %s attribute type — already exists\n", t.name)
		}
	}
	return nil
}

// ensureRelationshipTypes seeds starter relationship types; relies on the
// UNIQUE(a_is_to_b) constraint added by migration 000009.
func ensureRelationshipTypes(db *sql.DB, out io.Writer) error {
	types := []struct{ aIsToB, bIsToA, description string }{
		{"Next of Kin", "Next of Kin", "Generic next-of-kin relationship captured at reception (journey §1b)"},
		{"Spouse", "Spouse", "Husband or wife"},
		{"Daughter", "Parent", "Daughter of the patient"},
		{"Son", "Parent", "Son of the patient"},
		{"Other", "Other", "Any relationship not covered by the other types"},
	}
	for _, t := range types {
		res, err := db.Exec(
			`INSERT INTO relationship_types (a_is_to_b, b_is_to_a, description)
			 VALUES ($1, $2, $3)
			 ON CONFLICT (a_is_to_b) DO NOTHING`,
			t.aIsToB, t.bIsToA, t.description,
		)
		if err != nil {
			return fmt.Errorf("bootstrap: ensure relationship type %q: %w", t.aIsToB, err)
		}
		n, _ := res.RowsAffected()
		if n > 0 {
			fmt.Fprintf(out, "  ✓  %s relationship type — created\n", t.aIsToB)
		} else {
			fmt.Fprintf(out, "  ✓  %s relationship type — already exists\n", t.aIsToB)
		}
	}
	return nil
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

// ensureInstallation seeds the single installations row every instance
// needs (see that table's own schema comment: "single row populated at
// first setup"). facility_name/kmhfl_code/county/sub_county/country/
// currency_code are left NULL — a real admin fills those in afterward via
// `tabibu admin installation update` (or a future admin-module screen), not
// guessed here. schema_version is read from golang-migrate's own
// schema_migrations table so it reflects whatever was actually applied,
// not a hardcoded guess that would drift as migrations are added.
func ensureInstallation(db *sql.DB, out io.Writer) error {
	var schemaVersion string
	if err := db.QueryRow(`SELECT version::text FROM schema_migrations ORDER BY version DESC LIMIT 1`).Scan(&schemaVersion); err != nil {
		schemaVersion = ""
	}

	res, err := db.Exec(
		`INSERT INTO installations (id, schema_version, app_version, installed_by)
		 VALUES (1, $1, $2, '__system__')
		 ON CONFLICT (id) DO NOTHING`,
		schemaVersion, serverconfig.CurrentVersion,
	)
	if err != nil {
		return fmt.Errorf("bootstrap: ensure installation: %w", err)
	}
	n, _ := res.RowsAffected()
	if n > 0 {
		fmt.Fprintf(out, "  ✓  Installation record (id=1) — created\n")
	} else {
		fmt.Fprintf(out, "  ✓  Installation record (id=1) — already exists\n")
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
