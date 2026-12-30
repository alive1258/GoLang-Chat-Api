package auth

import (
	"encoding/json"
	"net/http"

	"real-time-chat-api/pkg/response"
	"real-time-chat-api/pkg/validator"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler { return &Handler{svc: svc} }

type registerReq struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if !validator.Username(req.Username) {
		response.Error(w, http.StatusBadRequest, "invalid username (3-32 alphanumeric/underscore)")
		return
	}
	if !validator.Email(req.Email) {
		response.Error(w, http.StatusBadRequest, "invalid email")
		return
	}
	if !validator.Password(req.Password) {
		response.Error(w, http.StatusBadRequest, "password must be at least 6 characters")
		return
	}

	u, tok, err := h.svc.Register(r.Context(), RegisterInput{
		Username: req.Username, Email: req.Email, Password: req.Password,
	})
	if err != nil {
		response.Error(w, http.StatusConflict, err.Error())
		return
	}
	response.Created(w, map[string]interface{}{
		"user":  map[string]interface{}{"id": u.ID, "username": u.Username, "email": u.Email},
		"token": tok,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req registerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	u, tok, err := h.svc.Login(r.Context(), req.Username, req.Password)
	if err != nil {
		response.Error(w, http.StatusUnauthorized, err.Error())
		return
	}
	response.OK(w, map[string]interface{}{
		"user":  map[string]interface{}{"id": u.ID, "username": u.Username, "email": u.Email},
		"token": tok,
	})
}