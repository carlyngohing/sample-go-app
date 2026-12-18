package users

import (
    "database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/CVWO/sample-go-app/internal/api"
	users "github.com/CVWO/sample-go-app/internal/dataaccess"
)

const (
	ListUsers = "users.HandleList"

	SuccessfulListUsersMessage = "Successfully listed users"
	ErrRetrieveDatabase        = "Failed to retrieve database in %s"
	ErrRetrieveUsers           = "Failed to retrieve users in %s"
	ErrEncodeView              = "Failed to retrieve users in %s"
)

func HandleList(w http.ResponseWriter,
r *http.Request,
db *sql.DB,) (*api.Response, error) {
    userList, err := users.List(db)

	if err != nil {
		return nil, fmt.Errorf(ErrRetrieveDatabase+": %w", ListUsers, err)
	}

	data, err := json.Marshal(userList)
	if err != nil {
		return nil, fmt.Errorf(ErrEncodeView+": %w", ListUsers, err)
	}

	return &api.Response{
		Payload: api.Payload{
			Data: data,
		},
		Messages: []string{SuccessfulListUsersMessage},
	}, nil
}
