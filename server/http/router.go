package http

import (
	container "ragpilot/container"
	"ragpilot/pkg/config"

	"github.com/gofiber/fiber/v3"
)

func routerSetup(engine *fiber.App, presenter *container.Presenter) {
	app := engine.Group(config.Param.Apps.BaseUrl)

	api := app.Group("/api")
	api.Get("/health", presenter.HttpHandler.HealthCheck)

	v1 := api.Group("/v1")
	v1.Post("/login", presenter.HttpHandler.LoginHandler)
	v1.Post("/chat", authMiddleware(presenter), rateLimitMiddleware(presenter), presenter.HttpHandler.ChatHandler)
	v1.Post("/update-knowledge", authMiddleware(presenter), presenter.HttpHandler.UpdateKnowledgeHandler)
}
