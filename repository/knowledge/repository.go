package knowledge

import (
	"context"
	"ragpilot/model/database"
	"ragpilot/pkg/session"

	"github.com/jackc/pgx/v5/pgxpool"
)

type KnowledgeRepository struct {
	session *session.Session
	Pgx     *pgxpool.Pool
}

type Knowledge struct {
	ID       int
	Source   string
	Content  string
	Distance float64
	Language string
	Tags     []string
}

type KnowledgeRepositoryInt interface {
	SetSession(session *session.Session)
	GetClient(username string) (database.Client, error)
	Insert(ctx context.Context, source string, content string, embedding []float32, language string, tags []string) error
	Search(ctx context.Context, embedding []float32) ([]Knowledge, error)
	DeleteAll(ctx context.Context) error
}

func New(db *pgxpool.Pool) KnowledgeRepositoryInt {
	return &KnowledgeRepository{
		Pgx: db,
	}
}

func (r *KnowledgeRepository) SetSession(s *session.Session) {
	r.session = s
}
