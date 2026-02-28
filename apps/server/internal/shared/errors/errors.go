package errors

import (
	"errors"
	"fmt"
	"net/http"

	"server/internal/shared/logger"

	"github.com/gofiber/fiber/v3"
	"go.opentelemetry.io/otel/trace"
)

type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
	Cause      error  `json:"-"`
}

func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	return e.Code
}

func BadRequest(code string, cause error) *AppError {
	return &AppError{Code: code, Message: "bad request", HTTPStatus: http.StatusBadRequest, Cause: cause}
}

func Unauthorized(code string, cause error) *AppError {
	return &AppError{Code: code, Message: "unauthorized", HTTPStatus: http.StatusUnauthorized, Cause: cause}
}

func Forbidden(code string, cause error) *AppError {
	return &AppError{Code: code, Message: "forbidden", HTTPStatus: http.StatusForbidden, Cause: cause}
}

func Internal(code string, cause error) *AppError {
	return &AppError{Code: code, Message: "internal error", HTTPStatus: http.StatusInternalServerError, Cause: cause}
}

func FiberErrorHandler(log *logger.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		var appErr *AppError
		if errors.As(err, &appErr) {
			status := appErr.HTTPStatus
			if status == 0 {
				status = http.StatusInternalServerError
			}
			return writeProblem(c, status, appErr.Code, appErr.Message, appErr.Cause)
		}

		var fe *fiber.Error
		if errors.As(err, &fe) {
			return writeProblem(c, fe.Code, "fiber_error", fe.Message, err)
		}

		log.Error("unhandled error", logger.Err(err))
		return writeProblem(c, http.StatusInternalServerError, "internal", "internal error", err)
	}
}

func writeProblem(c fiber.Ctx, status int, code, message string, cause error) error {
	requestID := ""
	if v, ok := c.Locals("requestid").(string); ok {
		requestID = v
	}
	if requestID == "" {
		requestID = c.Get("X-Request-ID")
	}

	sc := trace.SpanContextFromContext(c.Context())
	traceID := ""
	if sc.IsValid() {
		traceID = sc.TraceID().String()
	}

	title := http.StatusText(status)
	if title == "" {
		title = "Error"
	}

	problem := map[string]any{
		"type":      fmt.Sprintf("https://errors.local/%s", code),
		"title":     title,
		"status":    status,
		"detail":    message,
		"instance":  c.OriginalURL(),
		"code":      code,
		"requestId": requestID,
		"traceId":   traceID,
	}

	_ = cause

	c.Set("Content-Type", "application/problem+json")
	return c.Status(status).JSON(problem)
}
