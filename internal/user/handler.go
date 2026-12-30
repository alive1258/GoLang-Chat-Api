package user

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"

	"appointment-booking-api/pkg/middleware"
	"appointment-booking-api/pkg/response"
)

type Handler struct{ svc *Service }

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

func (h *Handler) Me(c echo.Context) error {
	userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
	u, err := h.svc.Get(c.Request().Context(), userID)
	if err != nil {
		return response.NotFound(c, "user not found")
	}
	return response.OK(c, "profile retrieved", u)
}

type updateProfileRequest struct {
	Name string `json:"name" validate:"required,min=2,max=150"`
}

func (h *Handler) UpdateMe(c echo.Context) error {
	userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
	var req updateProfileRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body", err.Error())
	}
	if err := c.Validate(req); err != nil {
		return response.BadRequest(c, "validation failed", err.Error())
	}
	if err := h.svc.UpdateProfile(c.Request().Context(), userID, req.Name); err != nil {
		return response.Internal(c, "failed to update profile")
	}
	return response.OK(c, "profile updated", nil)
}

type changePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

func (h *Handler) ChangePassword(c echo.Context) error {
	userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
	var req changePasswordRequest
	if err := c.Bind(&req); err != nil {
		return response.BadRequest(c, "invalid request body", err.Error())
	}
	if err := c.Validate(req); err != nil {
		return response.BadRequest(c, "validation failed", err.Error())
	}
	if err := h.svc.ChangePassword(c.Request().Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		return response.Internal(c, "failed to change password")
	}
	return response.OK(c, "password changed", nil)
}

func (h *Handler) DeactivateMe(c echo.Context) error {
	userID, _ := uuid.Parse(c.Get(middleware.ContextUserID).(string))
	if err := h.svc.Deactivate(c.Request().Context(), userID); err != nil {
		return response.Internal(c, "failed to deactivate account")
	}
	return response.OK(c, "account deactivated", nil)
}