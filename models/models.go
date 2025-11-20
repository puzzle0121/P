package models

import "time"

type UserType string

const (
	UserTypeAdmin  UserType = "admin"
	UserTypeNormal UserType = "normal"
)

type TaskStatus string

const (
	TaskStatusAvailable TaskStatus = "available"
	TaskStatusTaken     TaskStatus = "taken"
	TaskStatusSubmitted TaskStatus = "submitted"
	TaskStatusApproved  TaskStatus = "approved"
	TaskStatusRejected  TaskStatus = "rejected"
)

type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	Email     string    `json:"email"`
	UserType  UserType  `json:"user_type"`
	Points    int       `json:"points"`
	CreatedAt time.Time `json:"created_at"`
}

type Task struct {
	ID               string     `json:"id"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	Content          string     `json:"content"`
	TaskType         string     `json:"task_type"`
	Points           int        `json:"points"`
	CreatedBy        string     `json:"created_by"`
	CreatedAt        time.Time  `json:"created_at"`
	Deadline         time.Time  `json:"deadline"`
	Status           TaskStatus `json:"status"`
	TakenBy          *string    `json:"taken_by,omitempty"`
	TakenAt          *time.Time `json:"taken_at,omitempty"`
	SubmittedAt      *time.Time `json:"submitted_at,omitempty"`
	SubmittedContent *string    `json:"submitted_content,omitempty"`
	ReviewedBy       *string    `json:"reviewed_by,omitempty"`
	ReviewedAt       *time.Time `json:"reviewed_at,omitempty"`
}

type PointsRecord struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	TaskID    string    `json:"task_id"`
	Points    int       `json:"points"`
	Type      string    `json:"type"`
	Reason    string    `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}

type RegisterRequest struct {
	Username string   `json:"username" binding:"required"`
	Password string   `json:"password" binding:"required"`
	Email    string   `json:"email" binding:"required"`
	UserType UserType `json:"user_type" binding:"required"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type CreateTaskRequest struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	Content     string    `json:"content" binding:"required"`
	TaskType    string    `json:"task_type" binding:"required"`
	Points      int       `json:"points" binding:"required"`
	Deadline    time.Time `json:"deadline" binding:"required"`
}

type UpdateTaskRequest struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Content     string    `json:"content"`
	TaskType    string    `json:"task_type"`
	Points      int       `json:"points"`
	Deadline    time.Time `json:"deadline"`
}

type SubmitTaskRequest struct {
	TaskID  string `json:"task_id" binding:"required"`
	Content string `json:"content" binding:"required"`
}

type ReviewTaskRequest struct {
	TaskID string `json:"task_id" binding:"required"`
	Pass   bool   `json:"pass"`
	Reason string `json:"reason"`
}
