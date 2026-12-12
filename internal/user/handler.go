// internal/user/handler.go
package user

import (
	"errors"
	"log"
	"net/http"

	"slatch/user-service/internal/httpx"

	"github.com/google/uuid"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/v1/users", h.List)
	mux.HandleFunc("POST /api/v1/users", h.Create)
	mux.HandleFunc("GET /api/v1/users/{uuid}", h.Get)
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.svc.List(r.Context())
	if err != nil {
		log.Print(err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	userResponses := make([]UserResponse, 0, len(users))
	for _, u := range users {
		userResponses = append(userResponses, toResponse(u))
	}

	httpx.WriteJSON(w, http.StatusOK, userResponses)
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	u, err := h.svc.Create(r.Context())
	if err != nil {
		log.Print(err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	httpx.WriteJSON(w, http.StatusCreated, toResponse(u))
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	uid, err := uuid.Parse(r.PathValue("uuid"))
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "invalid uuid")
		return
	}

	u, err := h.svc.Get(r.Context(), uid)
	if errors.Is(err, ErrNotFound) {
		httpx.WriteError(w, http.StatusNotFound, "user not found")
		return
	}

	if err != nil {
		log.Print(err)
		httpx.WriteError(w, http.StatusInternalServerError, "internal error")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, toResponse(u))
}

func toResponse(u User) UserResponse {
	return UserResponse{UUID: u.UUID, CreatedAt: u.CreatedAt}
}
