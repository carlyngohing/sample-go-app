package models

type Topic struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	AuthorID    int64  `json:"author_id"`
	Author      string `json:"author"`
	Description string `json:"description"`
	DateCreated string `json:"date_created"`
}
