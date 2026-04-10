package forms

// TaskForm - untuk create/update task
type TaskForm struct {
	Title       string `form:"title" json:"title" binding:"required,min=3,max=255"`
	Description string `form:"description" json:"description" binding:"required,min=10"`
}

// TaskStatusForm - untuk update status
type TaskStatusForm struct {
	Status string `form:"status" json:"status" binding:"required,oneof=pending in_progress completed cancelled"`
}

// TaskMessages - validation error messages untuk task form
var TaskMessages = ValidationMessages{
	"Title": {
		"required": "Task title is required",
		"min":      "Title must be at least 3 characters",
		"max":      "Title cannot exceed 255 characters",
	},
	"Description": {
		"required": "Task description is required",
		"min":      "Description must be at least 10 characters",
	},
	"Status": {
		"required": "Status is required",
		"oneof":    "Status must be one of: pending, in_progress, completed, cancelled",
	},
}
