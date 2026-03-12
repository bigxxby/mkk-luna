package models

import "errors"

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTeamNotFound       = errors.New("team not found")
	ErrTaskNotFound       = errors.New("task not found")
	ErrForbidden          = errors.New("forbidden: insufficient permissions")
	ErrAlreadyMember      = errors.New("user is already a member of this team")
	ErrNotTeamMember      = errors.New("user is not a member of this team")
	ErrAssigneeNotMember  = errors.New("assignee is not a member of this team")
)

type APIError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
