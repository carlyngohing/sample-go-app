package dataaccess

import (
	"context"
	"database/sql"
	"fmt"
)

type Resource string

const (
	TopicResource   Resource = "topic"
	PostResource    Resource = "post"
	CommentResource Resource = "comment"
)

func FindOwnerID(ctx context.Context, db *sql.DB, resource Resource, id int64) (int64, error) {
	// Use fixed queries so resource names can never become SQL input.
	var query string
	switch resource {
	case TopicResource:
		query = "SELECT author_id FROM topics WHERE id = ?"
	case PostResource:
		query = "SELECT author_id FROM posts WHERE id = ?"
	case CommentResource:
		query = "SELECT author_id FROM comments WHERE id = ?"
	default:
		return 0, fmt.Errorf("unsupported resource: %q", resource)
	}
	var ownerID int64
	err := db.QueryRowContext(ctx, query, id).Scan(&ownerID)
	return ownerID, err
}
