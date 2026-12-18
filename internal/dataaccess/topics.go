package dataaccess

import (
	"context"
	"database/sql"

	"github.com/CVWO/sample-go-app/internal/models"
)

const topicView = `
	SELECT t.id, t.title, t.author_id, u.username, t.description, t.date_created
	FROM topics t JOIN users u ON u.id = t.author_id
`

func ListTopics(db *sql.DB) ([]models.Topic, error) {
	rows, err := db.Query(topicView + " ORDER BY t.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	topics := make([]models.Topic, 0)
	for rows.Next() {
		var topic models.Topic
		if err := rows.Scan(&topic.ID, &topic.Title, &topic.AuthorID, &topic.Author, &topic.Description, &topic.DateCreated); err != nil {
			return nil, err
		}
		topics = append(topics, topic)
	}
	return topics, rows.Err()
}

func FindTopicByID(ctx context.Context, db *sql.DB, id int64) (*models.Topic, error) {
	var topic models.Topic
	err := db.QueryRowContext(ctx, topicView+" WHERE t.id = ?", id).Scan(
		&topic.ID, &topic.Title, &topic.AuthorID, &topic.Author, &topic.Description, &topic.DateCreated,
	)
	if err != nil {
		return nil, err
	}
	return &topic, nil
}

func CreateTopic(ctx context.Context, db *sql.DB, authorID int64, title, description string) (*models.Topic, error) {
	result, err := db.ExecContext(ctx, `
		INSERT INTO topics (author_id, title, description) VALUES (?, ?, ?)
	`, authorID, title, description)
	if err != nil {
		return nil, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	return FindTopicByID(ctx, db, id)
}

func UpdateTopic(ctx context.Context, db *sql.DB, id, authorID int64, title, description string) (*models.Topic, error) {
	// Keep the ownership condition in the write as well as in middleware.
	result, err := db.ExecContext(ctx, `
		UPDATE topics SET title = ?, description = ? WHERE id = ? AND author_id = ?
	`, title, description, id, authorID)
	if err := requireAffectedRow(result, err); err != nil {
		return nil, err
	}
	return FindTopicByID(ctx, db, id)
}

func DeleteTopic(ctx context.Context, db *sql.DB, id, authorID int64) error {
	result, err := db.ExecContext(ctx, "DELETE FROM topics WHERE id = ? AND author_id = ?", id, authorID)
	return requireAffectedRow(result, err)
}

func requireAffectedRow(result sql.Result, err error) error {
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return sql.ErrNoRows
	}
	return nil
}
