package dataaccess

import (
	"database/sql"
	"errors"

	"github.com/CVWO/sample-go-app/internal/models"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var ErrUsernameTaken = errors.New("username already taken")

func CreateUser(
	db *sql.DB,
	username string,
	passwordHash string,
) (int64, error) {
	result, err := db.Exec(`
    INSERT INTO users (username, password_hash)
    VALUES (?, ?)
    `, username, passwordHash)

	if err != nil {
		var sqliteErr *sqlite.Error
		if errors.As(err, &sqliteErr) && sqliteErr.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE {
			return 0, ErrUsernameTaken
		}
		return 0, err
	}

	return result.LastInsertId()

}

func FindByUsername(
	db *sql.DB,
	username string,
) (*models.AuthUser, error) {
	var user models.AuthUser

	err := db.QueryRow(`
        SELECT id, username, password_hash
        FROM users
        WHERE username = ?
    `, username).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func FindById(
	db *sql.DB,
	id int64,
) (*models.AuthUser, error) {
	var user models.AuthUser

	err := db.QueryRow(`
        SELECT id, username
        FROM users
        WHERE id = ?
    `, id).Scan(
		&user.ID,
		&user.Username,
	)

	if err != nil {
		return nil, err
	}

	return &user, nil
}
