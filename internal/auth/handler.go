package auth

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"appointment-booking-api/pkg/errors"
	"appointment-booking-api/pkg/middleware"
	"appointment-booking-api/pkg/response"
)

type Handler struct {
    svc *Service
}

func NewHandler(svc *Service) *Handler {
    return &Handler{svc: svc}
}

func (h *Handler) Register(c echo.Context) error {
    var req RegisterRequest
    if err := c.Bind(&req); err != nil {
        return response.BadRequest(c, "invalid request body", err.Error())
    }
    if err := c.Validate(req); err != nil {
        return response.BadRequest(c, "validation failed", err.Error())
    }
    res, err := h.svc.Register(c.Request().Context(), req)
    if err != nil {
        if err == errors.ErrConflict {
            return response.Conflict(c, "email already registered")
        }
        return response.Internal(c, "failed to register user")
    }
    return response.Created(c, "user registered successfully", res)
}

func (h *Handler) Login(c echo.Context) error {
    var req LoginRequest
    if err := c.Bind(&req); err != nil {
        return response.BadRequest(c, "invalid request body", err.Error())
    }
    if err := c.Validate(req); err != nil {
        return response.BadRequest(c, "validation failed", err.Error())
    }
    res, err := h.svc.Login(c.Request().Context(), req)
    if err != nil {
        if err == errors.ErrInvalidCredential {
            return response.Unauthorized(c, "invalid email or password")
        }
        if err == errors.ErrForbidden {
            return response.Forbidden(c, "account is inactive")
        }
        return response.Internal(c, "login failed")
    }
    return response.OK(c, "login successful", res)
}

func (h *Handler) Refresh(c echo.Context) error {
    var req RefreshRequest
    if err := c.Bind(&req); err != nil {
        return response.BadRequest(c, "invalid request body", err.Error())
    }
    if err := c.Validate(req); err != nil {
        return response.BadRequest(c, "validation failed", err.Error())
    }
    res, err := h.svc.Refresh(c.Request().Context(), req.RefreshToken)
    if err != nil {
        return response.Unauthorized(c, "invalid refresh token")
    }
    return response.OK(c, "token refreshed", res)
}

func (h *Handler) Logout(c echo.Context) error {
    var req RefreshRequest
    if err := c.Bind(&req); err != nil {
        return response.BadRequest(c, "invalid request body", err.Error())
    }
    if err := h.svc.Logout(c.Request().Context(), req.RefreshToken); err != nil {
        return response.Internal(c, "logout failed")
    }
    return response.OK(c, "logout successful", nil)
}

func (h *Handler) Me(c echo.Context) error {
    userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
    user, err := h.svc.Me(c.Request().Context(), userID)
    if err != nil {
        return response.NotFound(c, "user not found")
    }
    return response.OK(c, "user profile retrieved", user)
}