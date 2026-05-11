package models

type Task struct {
	Id          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
	UserId      int    `json:"user_id"`
}

type TaskFilter struct {
	Search string
	Done   string
	Limit  int
	Offset int
}
