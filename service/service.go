package service

import (
	"fmt"
	"ragpilot/helper/vo"
	"ragpilot/model/app"
	"ragpilot/pkg/embedding"
	"ragpilot/pkg/jwtutil"
	"ragpilot/pkg/llm"
	"ragpilot/pkg/redis"
	"ragpilot/pkg/session"
	"ragpilot/repository/action"
	"ragpilot/repository/knowledge"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	session    *session.Session
	embedder   *embedding.Embedder
	llm        *llm.Gemini
	repo       knowledge.KnowledgeRepositoryInt
	actionRepo action.ActionRepositoryInt
	redis      redis.RedisInt
}

type ServiceInt interface {
	SetSession(session *session.Session)
	Chat(request *app.ChatRequest) (app.ChatResponse, error)
	// Transaction(request *proto.Request) (*proto.Response, error)
	Login(request app.LoginRequest) (app.LoginResponse, error)
	AuthValidation(auth string) error
	Retrieve(query string) ([]knowledge.Knowledge, error)
	ClassifyIntent(message string) (string, error)
	UpdateKnowledge() error
}

func New(repo knowledge.KnowledgeRepositoryInt, embedder *embedding.Embedder, llm *llm.Gemini, redis redis.RedisInt, actionRepo action.ActionRepositoryInt) ServiceInt {
	return &Service{
		embedder:   embedder,
		llm:        llm,
		repo:       repo,
		actionRepo: actionRepo,
		redis:      redis,
	}
}

func (s *Service) SetSession(session *session.Session) {
	s.session = session
}

func (s *Service) AuthValidation(auth string) (err error) {
	const bearerPrefix = "Bearer "
	if strings.HasPrefix(auth, bearerPrefix) {
		tokenString := strings.TrimSpace(auth[len(bearerPrefix):])
		claims, err := jwtutil.ValidateToken(tokenString)
		if err != nil {
			return err
		}
		s.session.SetClientId(claims.UserID)
		return nil
	}

	authData := vo.AuthDecode(auth)
	if !authData.IsValid {
		err = fmt.Errorf("Authorization Invalid")
		return
	}

	client, err := s.repo.GetClient(authData.Username)
	if err != nil {
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(client.PasswordHash), []byte(authData.Password))
	if err != nil {
		return err
	}

	s.session.SetClientId(client.Id)
	return nil
}

func (s *Service) Login(request app.LoginRequest) (resp app.LoginResponse, err error) {
	client, err := s.repo.GetClient(request.Username)
	if err != nil {
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(client.PasswordHash), []byte(request.Password))
	if err != nil {
		return
	}

	token, err := jwtutil.GenerateToken(request.Username, client.Id)
	if err != nil {
		return
	}

	resp = app.LoginResponse{
		Token:     token,
		ExpiresIn: 3600,
	}
	s.session.SetClientId(client.Id)
	return
}
