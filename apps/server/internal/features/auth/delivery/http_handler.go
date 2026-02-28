package delivery

import (
	"errors"

	"server/internal/features/auth/application"
	sharedErrors "server/internal/shared/errors"

	"github.com/gofiber/fiber/v3"
)

type Handler struct {
	Login *application.LoginUseCase
	Refresh *application.RefreshUseCase
	Logout *application.LogoutUseCase
}

func (h *Handler) Register(r fiber.Router) {
	auth := r.Group("/auth")
	auth.Post("/login", h.login)
	auth.Post("/refresh", h.refresh)
	auth.Post("/logout", h.logout)
}

func (h *Handler) login(c fiber.Ctx) error {
	var req application.LoginRequest
	if err := c.Bind().Body(&req); err != nil {
		return sharedErrors.BadRequest("invalid_json", err)
	}
	if req.Email == "" || req.Password == "" {
		return sharedErrors.BadRequest("invalid_input", errors.New("email/password required"))
	}

	res, err := h.Login.Execute(c.Context(), req)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *Handler) refresh(c fiber.Ctx) error {
	var req application.RefreshRequest
	if err := c.Bind().Body(&req); err != nil {
		return sharedErrors.BadRequest("invalid_json", err)
	}
	if req.RefreshToken == "" {
		return sharedErrors.BadRequest("invalid_input", errors.New("refreshToken required"))
	}

	res, err := h.Refresh.Execute(c.Context(), req)
	if err != nil {
		return err
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func (h *Handler) logout(c fiber.Ctx) error {
	var req application.LogoutRequest
	if err := c.Bind().Body(&req); err != nil {
		return sharedErrors.BadRequest("invalid_json", err)
	}
	if err := h.Logout.Execute(c.Context(), req); err != nil {
		return err
	}
	return c.SendStatus(fiber.StatusNoContent)
}
