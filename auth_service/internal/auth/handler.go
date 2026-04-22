package auth

import (
	"log/slog"
	"net/http"

	"github.com/dngrudin/notes_system/auth_service/pkg/logger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/render"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type Handler interface {
	Register(router *chi.Mux)
}

type handler struct {
	service   Service
	validator *validator.Validate
}

func NewHandler(service Service) Handler {
	return &handler{service: service, validator: validator.New()}
}

func (h *handler) Register(router *chi.Mux) {
	// Public routes
	router.Group(func(r chi.Router) {
		r.Post("/auth/login", h.loginUser)
		r.Post("/auth/register", h.registerUser)
		r.Post("/auth/refresh", h.refreshToken)
	})

	// Protected routes
	router.Group(func(r chi.Router) {
		r.Use(AuthMiddleware(h.service.GetJWTManager()))

		r.Post("/auth/logout", h.logoutUser)
		r.Get("/auth/profile", h.getUserProfile)
	})
}

func (h *handler) registerUser(w http.ResponseWriter, r *http.Request) {
	log := slog.Default().With(slog.String("handler", "registerUser"))

	req := &RegisterRequestDto{}
	if err := render.Bind(r, req); err != nil {
		log.Error("Invalid request body", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid request body"))
		return
	}

	if err := h.validator.Struct(req); err != nil {
		log.Error("Email or password is invalid", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Email or password is invalid"))
		return
	}

	user, err := h.service.Register(r.Context(), UserAuthParams{Email: req.Email, Password: req.Password})

	if err != nil {
		render.Render(w, r, WrapErrorResponse(err))
		return
	}

	response := &RegisterResponseDto{
		ID:        user.ID,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
	}

	render.Render(w, r, response)
}

func (h *handler) loginUser(w http.ResponseWriter, r *http.Request) {
	log := slog.Default().With(slog.String("handler", "loginUser"))

	req := &LoginRequestDto{}
	if err := render.Bind(r, req); err != nil {
		log.Error("Invalid request body", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid request body"))
		return
	}

	if err := h.validator.Struct(req); err != nil {
		log.Error("Email or password is invalid", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Email or password is invalid"))
		return
	}

	tokenPair, err := h.service.Login(r.Context(), UserAuthParams{Email: req.Email, Password: req.Password})
	if err != nil {
		render.Render(w, r, WrapErrorResponse(err))
		return
	}

	response := &LoginResponseDto{AccessToken: tokenPair.AccessToken, RefreshToken: tokenPair.RefreshToken}

	render.Render(w, r, response)
}

func (h *handler) logoutUser(w http.ResponseWriter, r *http.Request) {
	log := slog.Default().With(slog.String("handler", "logoutUser"))

	req := &LogoutRequestDto{}
	if err := render.Bind(r, req); err != nil {
		log.Error("Invalid request body", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid request body"))
		return
	}

	if err := h.validator.Struct(req); err != nil {
		log.Error("User id is invalid", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "User id is invalid"))
		return
	}

	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		log.Error("User id is invalid", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "User id is invalid"))
		return
	}

	err = h.service.Logout(r.Context(), userID)
	if err != nil {
		render.Render(w, r, WrapErrorResponse(err))
	}
}

func (h *handler) refreshToken(w http.ResponseWriter, r *http.Request) {
	log := slog.Default().With(slog.String("handler", "refreshToken"))

	req := &RefreshRequestDto{}
	if err := render.Bind(r, req); err != nil {
		log.Error("Invalid request body", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid request body"))
		return
	}

	if err := h.validator.Struct(req); err != nil {
		log.Error("Invalid refresh token", logger.Err(err))
		render.Render(w, r, NewErrorResponse(http.StatusBadRequest, "Invalid refresh token"))
		return
	}

	tokenPair, err := h.service.RefreshToken(r.Context(), req.RefreshToken)
	if err != nil {
		render.Render(w, r, WrapErrorResponse(err))
		return
	}

	response := &RefreshResponseDto{AccessToken: tokenPair.AccessToken, RefreshToken: tokenPair.RefreshToken}

	render.Render(w, r, response)
}

func (h *handler) getUserProfile(w http.ResponseWriter, r *http.Request) {
	log := slog.Default().With(slog.String("handler", "getUserProfile"))

	userID, ok := r.Context().Value(UserIDKey).(uuid.UUID)
	if !ok {
		log.Error("Unauthorized user")
		render.Render(w, r, NewErrorResponse(http.StatusUnauthorized, "Unauthorized user"))
		return
	}

	user, err := h.service.GetUser(r.Context(), userID)
	if err != nil {
		render.Render(w, r, NewErrorResponse(http.StatusInternalServerError, ""))
		return
	}

	if user == nil {
		log.Error("User not found")
		render.Render(w, r, NewErrorResponse(http.StatusNotFound, "User not found"))
		return
	}

	response := &GetUserProfileResponseDto{UserEmail: user.Email}

	render.Render(w, r, response)
}
