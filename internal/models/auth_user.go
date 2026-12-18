package models

type AuthUser struct {
    ID int64 `json:"id"`
    Username string `json:"username"`
    PasswordHash string `json:"-"`
}