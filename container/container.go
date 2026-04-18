package container

import (
	"ragpilot/handler"
	"ragpilot/pkg/config"
	"ragpilot/pkg/database"
	"ragpilot/pkg/embedding"
	"ragpilot/pkg/llm"
	"ragpilot/pkg/logger"
	"ragpilot/pkg/redis"
	"ragpilot/pkg/session"
	"ragpilot/repository/action"
	"ragpilot/repository/knowledge"
	"ragpilot/service"
)

type Presenter struct {
	HttpHandler handler.HttpHandler
	Redis       redis.RedisInt
	Service     service.ServiceInt
	Repository  knowledge.KnowledgeRepositoryInt
}

func New() (*Presenter, *session.Session) {
	param := config.Param
	logger.New(param.Logger)

	startUpSession := session.New()
	startUpSession.SetTraceId("START UP")

	dbClient := database.New(startUpSession, param.Database)
	redis := redis.New(startUpSession, param.Cache)
	embedder := embedding.New()
	llm := llm.NewGemini(param.Parameter.GeminiKey)

	repo := knowledge.New(dbClient)
	actionRepo := action.New()
	actionRepo.SetSession(startUpSession)

	serv := service.New(repo, embedder, llm, redis, actionRepo)

	// seed.Seed(context.Background(), embedder, repo)

	httpHandler := handler.NewHttp(serv)
	return &Presenter{
		HttpHandler: *httpHandler,
		Service:     serv,
		Repository:  repo,
		Redis:       redis,
	}, startUpSession
}

func (p *Presenter) SetSession(s *session.Session) {
	p.Repository.SetSession(s)
	p.Service.SetSession(s)
	p.Redis.SetSession(s)
}
