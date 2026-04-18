package http

import (
	"fmt"
	"strconv"
	"strings"

	Container "ragpilot/container"
	"ragpilot/helper/response"
	"ragpilot/helper/vo"
	"ragpilot/model/app"
	"ragpilot/pkg/session"

	"runtime"
	"time"

	"github.com/goccy/go-json"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)

func middlewragpilotetup(app *fiber.App, container *Container.Presenter) {
	app.Use(sessionMiddleware(container))
	app.Use(recoveryMiddleware)
	app.Use(logMiddleware)
	app.Use(cors.New())
}

func recoveryMiddleware(c fiber.Ctx) (err error) {
	defer func() {
		if r := recover(); r != nil {
			session := vo.Parse(c).Session

			// Capture the stack trace
			stackTrace := make([]byte, 1024)
			runtime.Stack(stackTrace, false)

			session.LogError("PANIC", fmt.Sprintf("Recovered from panic: %v\nStack Trace: %s", r, stackTrace))
			c.JSON(response.UNDEFINED(fmt.Sprintf("%v", r)))
		}
	}()
	return c.Next()
}

func sessionMiddleware(presenter *Container.Presenter) fiber.Handler {
	return func(c fiber.Ctx) error {
		traceId := vo.GenerateTraceId()

		headers := c.GetReqHeaders()
		headersTraceId := headers[vo.TraceId]
		if len(headersTraceId) != 0 {
			traceId = headersTraceId[0]
		}

		// campact json requestBody
		bodyMap := map[string]any{}
		bodyByte := c.Body()
		err := json.Unmarshal(bodyByte, &bodyMap)
		if err == nil {
			bodyByte, _ = json.Marshal(bodyMap)
		}

		newSess := session.New().
			SetTraceId(traceId).
			SetRequest(bodyByte).
			SetURL(c.OriginalURL()).
			SetHeader(headers).
			SetQuery(c.Queries()).
			SetMethod(c.Method())

		c.Locals(vo.AppSession, *newSess)
		presenter.SetSession(newSess)
		return c.Next()
	}
}

func logMiddleware(c fiber.Ctx) error {
	start := time.Now()
	session := c.Locals(vo.AppSession).(session.Session)

	// log request
	session.LogRequest(nil)
	code := strconv.Itoa(c.Response().StatusCode())
	msg := ""

	err := c.Next()
	if err != nil {
		msg = err.Error()
		resp := response.HttpResponse(response.INTERNAL_ERROR)
		session.LogResponse(time.Since(start), code, resp, msg)
		return c.JSON(resp)
	}

	resp := map[string]any{}
	bodyByte := c.Response().Body()
	err = json.Unmarshal(bodyByte, &resp)
	if err == nil {
		bodyByte, _ = json.Marshal(resp)
	}
	session.LogResponse(time.Since(start), code, resp, msg)
	return nil
}

func authMiddleware(presenter *Container.Presenter) fiber.Handler {
	return func(c fiber.Ctx) error {
		auth := c.Get("Authorization")
		if auth == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(response.UNAUTHORIZED)
		}

		if strings.HasPrefix(auth, "Bearer ") {
			// Bearer token validation
			if err := presenter.Service.AuthValidation(auth); err != nil {
				return c.Status(fiber.StatusUnauthorized).JSON(response.UNAUTHORIZED)
			}
		} else {
			return c.Status(fiber.StatusUnauthorized).JSON(response.UNAUTHORIZED)
		}

		return c.Next()
	}
}

func rateLimitMiddleware(presenter *Container.Presenter) fiber.Handler {
	const maxRequests = 10
	const window = time.Minute

	return func(c fiber.Ctx) error {
		session := c.Locals(vo.AppSession).(session.Session)
		if session.ClientId == 0 {
			return c.Status(fiber.StatusUnauthorized).JSON(response.UNAUTHORIZED)
		}

		key := fmt.Sprintf("rate_limit:chat:user:%d", session.ClientId)
		allowed, err := presenter.Redis.AllowRateLimit(key, maxRequests, window)
		if err != nil {
			session.LogError("Rate limit check failed", err.Error())
			return c.Status(fiber.StatusInternalServerError).JSON(response.INTERNAL_ERROR)
		}

		if !allowed {
			return c.Status(fiber.StatusTooManyRequests).JSON(&app.ChatResponse{Reply: "Rate limit exceeded. Please wait before sending more chat requests."})
		}

		return c.Next()
	}
}

func ErrorHandler(c fiber.Ctx, err error) error {
	return c.JSON(err.Error())
}
