package httpserver

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

func createTestSQLiteDB(t *testing.T) string {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "sample.db")
	db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer db.Close()

	stmts := []string{
		`CREATE TABLE users (id INTEGER PRIMARY KEY AUTOINCREMENT, name TEXT NOT NULL, email TEXT)`,
		`INSERT INTO users (name, email) VALUES ('Alice', 'alice@example.com')`,
		`INSERT INTO users (name, email) VALUES ('Bob', 'bob@example.com')`,
		`INSERT INTO users (name, email) VALUES ('Charlie', NULL)`,
	}
	for _, stmt := range stmts {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatalf("exec %q: %v", stmt, err)
		}
	}
	return dbPath
}

func TestOpenReadOnlySQLiteValidAndInvalid(t *testing.T) {
	dbPath := createTestSQLiteDB(t)
	db, info, err := openReadOnlySQLite(dbPath)
	if err != nil {
		t.Fatalf("expected valid sqlite db, got err: %v", err)
	}
	defer db.Close()
	if info.Size() <= 0 {
		t.Fatalf("expected non-zero size, got %d", info.Size())
	}

	var count int
	if err := db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("count rows: %v", err)
	}
	if count != 3 {
		t.Fatalf("expected 3 rows, got %d", count)
	}

	// Read-only enforcement: DELETE must fail
	if _, err := db.Exec("DELETE FROM users"); err == nil {
		t.Fatal("expected read-only db to reject DELETE")
	}

	// Non-SQLite file must be rejected
	notDB := filepath.Join(t.TempDir(), "fake.db")
	if err := os.WriteFile(notDB, []byte("hello world not a sqlite db"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := openReadOnlySQLite(notDB); err == nil {
		t.Fatal("expected non-sqlite file to be rejected")
	}
}

func TestIsAllowedReadOnlySQL(t *testing.T) {
	allowed := []string{
		"SELECT * FROM users",
		"  select id from users;",
		"-- comment\nSELECT 1",
		"/* block */ WITH cte AS (SELECT 1) SELECT * FROM cte",
		"PRAGMA table_info(users)",
		"EXPLAIN SELECT * FROM users",
	}
	for _, q := range allowed {
		if !isAllowedReadOnlySQL(q) {
			t.Errorf("expected allowed query: %q", q)
		}
	}

	blocked := []string{
		"",
		"-- only comment",
		"DELETE FROM users",
		"DROP TABLE users",
		"INSERT INTO users (name) VALUES ('x')",
		"UPDATE users SET name = 'x'",
		"SELECTIVE",
	}
	for _, q := range blocked {
		if isAllowedReadOnlySQL(q) {
			t.Errorf("expected blocked query: %q", q)
		}
	}
}
