package v1

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Handler struct {
}

func (h *Handler) RegisterRoutes() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(60 * time.Second))
	r.Use(WishlistSession)

	r.Post("/register", h.Register)
	r.Post("/login", h.Login)

	r.Group(func(r chi.Router) {
		r.Use(UserIdentity)

		r.Get("/wishlist", h.GetFavourite)
		r.Post("/wishlist/add", h.AddFavourite)
		r.Post("/wishlist/remove", h.RemoveFavourite)
		r.Post("/wishlist/clear", h.DeleteFavouriteList)
	})

	return r
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "INVALID_REQUEST", "invalid request")
		return
	}

	user, err := h.services.Auth.Register(r.Context(), service.RegisterInput{
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	})

	if err != nil {
		switch {
		case errors.Is(err, service.ErrInvalidRequest):
			writeError(w, 400, "INVALID_REQUEST", "invalid request")
		default:
			writeError(w, 500, "INTERNAL_ERROR", "internal server error")
		}
		return
	}

	writeJSON(w, 201, map[string]interface{}{
		"user": user,
	})
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "INVALID_REQUEST", "invalid request")
		return
	}

	token, err := h.services.Auth.Login(r.Context(), service.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})

	if err != nil {
		switch {
		case errors.Is(err, service.ErrUnauthorized):
			writeError(w, 401, "UNAUTHORIZED", "unauthorized")

		case errors.Is(err, service.ErrInvalidRequest):
			writeError(w, 400, "INVALID_REQUEST", "invalid request")

		default:
			writeError(w, 500, "INTERNAL_ERROR", "internal server error")
		}
		return
	}

	writeJSON(w, 200, map[string]string{
		"token": token,
	})
}

func (h *Handler) GetFavourite(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) AddFavourite(w http.ResponseWriter, r *http.Request) {
	user := getUser(r)

	if user.ID == "" {
		writeError(w, 400, "UNAUTHORIZED", "unauthorized")
		return
	}

	var req struct {
		tourID string `json:"tour_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, 400, "INVALID_REQUEST", "invalid request")
		return
	}
}

func (h *Handler) DeleteFavouriteList(w http.ResponseWriter, r *http.Request) {

}

func (h *Handler) RemoveFavourite(w http.ResponseWriter, r *http.Request) {

}

type User struct {
	ID   string
	Role string
}

func getUser(r *http.Request) User {
	user, ok := r.Context().Value(userCtxKey).(User)
	if !ok {
		return User{}
	}
	return user
}

func requireRole(w http.ResponseWriter, user User, role string) bool {
	if user.Role != role {
		writeError(w, 403, "FORBIDDEN", "access denied")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}
