package domain

// Task represents a to-do item
type Task struct {
	ID        int     `json:"id" example:"1"`
	Title     *string `json:"title" example:"Buy groceries"`
	Completed *bool   `json:"completed" example:"false"`
}
