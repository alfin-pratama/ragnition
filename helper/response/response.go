package response

import (
	"ragpilot/model/app"
)

const (
	NOT_FOUND_CODE    = 404
	BAD_REQUEST_CODE  = 400
	FORBIDDEN_CODE    = 403
	UNAUTHORIZED_CODE = 401
	SUCCESS_CODE      = 200
	UNDEFINED_CODE    = 500
)

const (
	SUCCESS = "SUCCESS"
	FAILED  = "FAILED"
)

const (
	NOT_FOUND_MSG      = "data not found"
	ALREADY_EXIST_MSG  = "data already exist"
	UNAUTHORIZED_MSG   = "unauthorized"
	OK_MSG             = "ok"
	SUCCESS_MSG        = "success"
	INTERNAL_ERROR_MSG = "internal server error"
)

var (
	NOT_FOUND      = new(FAILED, NOT_FOUND_MSG, NOT_FOUND_CODE)
	ALREADY_EXIST  = new(FAILED, ALREADY_EXIST_MSG, FORBIDDEN_CODE)
	UNAUTHORIZED   = new(FAILED, UNAUTHORIZED_MSG, UNAUTHORIZED_CODE)
	INTERNAL_ERROR = new(FAILED, INTERNAL_ERROR_MSG, UNDEFINED_CODE)
	OK             = new(SUCCESS, OK_MSG, SUCCESS_CODE)
)

func HttpResponse(protoRes *app.ChatResponse) (resp map[string]any) {
	return
}

func UNDEFINED(msg string) *app.ChatResponse {
	return &app.ChatResponse{}
}

func BAD_REQUEST(msg string) *app.ChatResponse {
	return &app.ChatResponse{}
}

func new(code, msg string, internalCode int) *app.ChatResponse {
	return &app.ChatResponse{
		Reply: msg,
	}
}
