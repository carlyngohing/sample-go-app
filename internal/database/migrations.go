package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Migrate initializes the schema and upgrades the legacy topics.author column.
// The table rebuild runs on one connection with foreign keys disabled so it
// cannot cascade-delete posts and comments while replacing the topics table.
func Migrate(db *sql.DB) (err error) {
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		return err
	}
	defer func() {
		_, restoreErr := conn.ExecContext(ctx, "PRAGMA foreign_keys = ON")
		err = errors.Join(err, restoreErr)
	}()

	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	if err := migrateTopicAuthors(ctx, tx); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, "PRAGMA foreign_key_check")
	if err != nil {
		return err
	}
	if rows.Next() {
		rows.Close()
		return errors.New("schema migration would leave invalid foreign-key references")
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	return tx.Commit()
}

func migrateTopicAuthors(ctx context.Context, tx *sql.Tx) error {
	rows, err := tx.QueryContext(ctx, "PRAGMA table_info(topics)")
	if err != nil {
		return err
	}
	var hasAuthor, hasAuthorID bool
	for rows.Next() {
		var index, notNull, primaryKey int
		var name, columnType string
		var defaultValue sql.NullString
		if err := rows.Scan(&index, &name, &columnType, &notNull, &defaultValue, &primaryKey); err != nil {
			rows.Close()
			return err
		}
		hasAuthor = hasAuthor || name == "author"
		hasAuthorID = hasAuthorID || name == "author_id"
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	if hasAuthorID && !hasAuthor {
		return nil
	}
	if !hasAuthor || hasAuthorID {
		return fmt.Errorf("unsupported topics schema: expected author or author_id column")
	}
	_, err = tx.ExecContext(ctx, `
		CREATE TABLE topics_migration (
			id INTEGER PRIMARY KEY,
			title TEXT NOT NULL,
			author_id INTEGER NOT NULL REFERENCES users(id),
			description TEXT NOT NULL,
			date_created TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
		);
		INSERT INTO topics_migration (id, title, author_id, description, date_created)
		SELECT id, title, author, description, date_created FROM topics;
		DROP TABLE topics;
		ALTER TABLE topics_migration RENAME TO topics;
	`)
	return err
}
