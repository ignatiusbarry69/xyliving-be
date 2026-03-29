package handler

import (
	"net/http"
	"xyliving-be/services/api-gateway/internal/grpcclient"
	"xyliving-be/services/api-gateway/internal/middleware"
	"xyliving-be/services/api-gateway/internal/response"
	authv1 "xyliving-be/shared/proto/auth/v1"

)

type AuthHandler struct {
	client *grpcclient.Clients
}

func NewAuthHandler(c *grpcclient.Clients) *AuthHandler {
	return &AuthHandler{client: c}
}

// Login godoc
// @Summary Login user
// @Description Authenticate user and return access & refresh tokens
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Login request"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest

	if !DecodeAndValidate(w, r, &req) {
		return
	}

	res, err := h.client.Auth.Login(r.Context(), &authv1.LoginRequest{
		Email:    req.Email,
		Password: req.Password,
	})

	if err != nil {

		response.HandleGRPCError(w, err)
		return
	}

	dto := AuthResponseDTO{
	AccessToken:  res.AccessToken,
	RefreshToken: res.RefreshToken,
	ExpiresIn:    res.ExpiresIn,
	User: &UserDTO{
		ID:    res.User.Id,
		Email: res.User.Email,
		Roles: res.User.Roles,
	},
}
	response.JSONSuccess(w, "login successful", dto)
}

// Register godoc
// @Summary Register user
// @Description Create a new user account
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Register request"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 409 {object} response.ErrorResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest

	if !DecodeAndValidate(w, r, &req) {
		return
	}
	res, err := h.client.Auth.Register(r.Context(), &authv1.RegisterRequest{
		Email:    req.Email,
		Password: req.Password,
	})

	if err != nil {
		response.HandleGRPCError(w, err)
		return
	}
	dto := AuthResponseDTO{
		AccessToken:  res.AccessToken,
		RefreshToken: res.RefreshToken,
		ExpiresIn:    res.ExpiresIn,
		User: &UserDTO{
			ID:    res.User.Id,
			Email: res.User.Email,
			Roles: res.User.Roles,
		},
	}
	response.JSONSuccess(w, "register successful", dto)
}

// Refresh godoc
// @Summary Refresh access token
// @Description Generate new access & refresh token
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RefreshRequest true "Refresh request"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /auth/refresh [post]
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest

	if !DecodeAndValidate(w, r, &req) {
		return
	}
	res, err := h.client.Auth.RefreshToken(r.Context(), &authv1.RefreshTokenRequest{
		RefreshToken: req.RefreshToken,
	})

	if err != nil {
		response.HandleGRPCError(w, err)
		return
	}

	dto := AuthResponseDTO{
		AccessToken:  res.AccessToken,
		RefreshToken: res.RefreshToken,
		ExpiresIn:    res.ExpiresIn,
		User: &UserDTO{
			ID:    res.User.Id,
			Email: res.User.Email,
			Roles: res.User.Roles,
		},
	}
	response.JSONSuccess(w, "token refreshed", dto)
}

// GetMe godoc
// @Summary Get current user
// @Description Get user info from JWT token
// @Tags Auth
// @Security BearerAuth
// @Produce json
// @Success 200 {object} response.SuccessResponse
// @Failure 401 {object} response.ErrorResponse
// @Router /auth/me [get]
func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*authv1.User)
	if !ok {
		response.JSONError(w, http.StatusUnauthorized, "unauthorized", "UNAUTHORIZED")
		return
	}
	dto := MeResponseDTO{
		ID:    user.Id,
		Roles: user.Roles,
	}

	response.JSONSuccess(w, "user fetched", dto)
}
