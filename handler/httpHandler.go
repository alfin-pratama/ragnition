package handler

import (
	"ragpilot/helper/response"
	"ragpilot/model/app"
	"ragpilot/service"

	"github.com/gofiber/fiber/v3"
)

type HttpHandler struct {
	Service service.ServiceInt
}

func NewHttp(service service.ServiceInt) *HttpHandler {
	return &HttpHandler{
		Service: service,
	}
}

func (h *HttpHandler) HealthCheck(c fiber.Ctx) error {
	return c.JSON(response.OK)
}

func (h *HttpHandler) LoginHandler(c fiber.Ctx) error {
	var req app.LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return err
	}

	resp, err := h.Service.Login(req)
	if err != nil {
		return err
	}

	return c.JSON(resp)
}

func (h *HttpHandler) ChatHandler(c fiber.Ctx) error {
	var req app.ChatRequest
	if err := c.Bind().Body(&req); err != nil {
		return err
	}

	resp, err := h.Service.Chat(&req)
	if err != nil {
		return err
	}

	return c.JSON(resp)
}

func (h *HttpHandler) UpdateKnowledgeHandler(c fiber.Ctx) error {
	err := h.Service.UpdateKnowledge()
	if err != nil {
		return c.Status(500).JSON(response.INTERNAL_ERROR)
	}

	return c.JSON(response.OK)
}
