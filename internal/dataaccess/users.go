package dataaccess

import (
	"database/sql"
	"github.com/CVWO/sample-go-app/internal/models"
)

func List(db *sql.DB) ([]models.User, error) {
	users := []models.User{
		{
			ID:   1,
			Name: "CVWO",
		},
	}
	return users, nil
}
