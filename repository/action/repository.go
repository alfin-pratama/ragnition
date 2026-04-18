package action

import (
	"context"
	"ragpilot/pkg/session"
)

type ActionRepository struct {
	session *session.Session
}

type AccountInfo struct {
	UserID   string
	Username string
	Name     string
	Email    string
	Status   string
}

type ActionResult struct {
	Success bool
	Message string
	Data    interface{}
}

type ActionRepositoryInt interface {
	SetSession(session *session.Session)
	GetAccountInfo(ctx context.Context, userID string) (AccountInfo, error)
	ResetPassword(ctx context.Context, userID string, newPassword string) (ActionResult, error)
}

func New() ActionRepositoryInt {
	return &ActionRepository{}
}

func (r *ActionRepository) SetSession(s *session.Session) {
	r.session = s
}
