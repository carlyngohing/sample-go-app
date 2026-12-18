package database

import (
	"database/sql"
	"path/filepath"
	"strings"
	"testing"
)

func migrationDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "migration.db")+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { db.Close() })
	return db
}

func execSQL(t *testing.T, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func assertForeignKeysEnabled(t *testing.T, db *sql.DB) {
	t.Helper()
	var enabled int
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&enabled); err != nil || enabled != 1 {
		t.Fatalf("foreign keys must be enabled: enabled=%d, error=%v", enabled, err)
	}
}

func TestMigrateFreshDatabase(t *testing.T) {
	db := migrationDB(t)
	for i := 0; i < 2; i++ {
		if err := Migrate(db); err != nil {
			t.Fatal(err)
		}
	}
	assertForeignKeysEnabled(t, db)
	var columnType string
	var notNull int
	if err := db.QueryRow(`SELECT type, "notnull" FROM pragma_table_info('topics') WHERE name = 'author_id'`).Scan(&columnType, &notNull); err != nil {
		t.Fatal(err)
	}
	if columnType != "INTEGER" || notNull != 1 {
		t.Fatal("topics.author_id must be a required integer")
	}
	if _, err := db.Exec("INSERT INTO topics (title, author_id, description) VALUES ('title', 999, 'description')"); err == nil {
		t.Fatal("topic authors must reference a real user")
	}
}

func TestMigrateLegacyTopicsPreservesContent(t *testing.T) {
	db := migrationDB(t)
	legacySchema := strings.Replace(schema, "author_id INTEGER NOT NULL REFERENCES users(id)", "author TEXT NOT NULL REFERENCES users(id)", 1)
	execSQL(t, db, legacySchema)
	execSQL(t, db, `
		INSERT INTO users (id, username, password_hash) VALUES (1, 'alice', 'saved hash'), (2, 'bob', 'other hash');
		INSERT INTO topics (id, title, author, description, date_created) VALUES (10, 'saved topic', '1', 'saved description', '2026-01-01 12:00:00');
		INSERT INTO posts (id, topic_id, author_id, title, body) VALUES (20, 10, 2, 'saved post', 'post body');
		INSERT INTO comments (id, post_id, author_id, body) VALUES (30, 20, 1, 'saved comment');
		INSERT INTO sessions (token, data, expiry) VALUES ('saved-token', X'0011', julianday('now', '+1 day'));
	`)
	for i := 0; i < 2; i++ {
		if err := Migrate(db); err != nil {
			t.Fatal(err)
		}
	}
	var authorID int64
	var title, description, created, storageType string
	if err := db.QueryRow("SELECT author_id, title, description, date_created, typeof(author_id) FROM topics WHERE id = 10").Scan(&authorID, &title, &description, &created, &storageType); err != nil {
		t.Fatal(err)
	}
	if authorID != 1 || title != "saved topic" || description != "saved description" || created != "2026-01-01 12:00:00" || storageType != "integer" {
		t.Fatal("migration changed saved topic data")
	}
	var savedPost, savedComment, savedSession, savedHash string
	if err := db.QueryRow(`SELECT p.body, c.body, hex(s.data), u.password_hash
		FROM posts p JOIN comments c ON c.post_id = p.id
		JOIN users u ON u.id = c.author_id CROSS JOIN sessions s
		WHERE p.id = 20 AND c.id = 30 AND s.token = 'saved-token'`).Scan(&savedPost, &savedComment, &savedSession, &savedHash); err != nil {
		t.Fatal(err)
	}
	if savedPost != "post body" || savedComment != "saved comment" || savedSession != "0011" || savedHash != "saved hash" {
		t.Fatal("migration changed related content, sessions, or credentials")
	}
	assertForeignKeysEnabled(t, db)
	// Cascades must still work after the table rebuild.
	execSQL(t, db, "DELETE FROM topics WHERE id = 10")
	var count int
	if err := db.QueryRow("SELECT (SELECT COUNT(*) FROM posts) + (SELECT COUNT(*) FROM comments)").Scan(&count); err != nil || count != 0 {
		t.Fatalf("cascade references were not preserved: count=%d, error=%v", count, err)
	}
}

func TestMigrationRollsBackInvalidAuthors(t *testing.T) {
	for _, author := range []string{"999", "1junk"} {
		t.Run(author, func(t *testing.T) {
			db := migrationDB(t)
			legacySchema := strings.Replace(schema, "author_id INTEGER NOT NULL REFERENCES users(id)", "author TEXT NOT NULL REFERENCES users(id)", 1)
			execSQL(t, db, legacySchema)
			execSQL(t, db, "PRAGMA foreign_keys = OFF")
			execSQL(t, db, "INSERT INTO users (id, username, password_hash) VALUES (1, 'alice', 'saved hash')")
			execSQL(t, db, "INSERT INTO topics (id, title, author, description) VALUES (10, 'saved topic', ?, 'description')", author)
			execSQL(t, db, "INSERT INTO posts (id, topic_id, author_id, title, body) VALUES (20, 10, 1, 'post', 'saved post')")
			execSQL(t, db, "PRAGMA foreign_keys = ON")
			if err := Migrate(db); err == nil {
				t.Fatal("an invalid author must fail migration without being reassigned")
			}
			var savedAuthor, savedPost string
			if err := db.QueryRow("SELECT t.author, p.body FROM topics t JOIN posts p ON p.topic_id = t.id WHERE t.id = 10").Scan(&savedAuthor, &savedPost); err != nil {
				t.Fatal(err)
			}
			if savedAuthor != author || savedPost != "saved post" {
				t.Fatal("failed migration did not roll back the original content")
			}
			assertForeignKeysEnabled(t, db)
		})
	}
}
