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

// ResendVerification godoc
// @Summary Resend verification email
// @Description Resend email verification token if account is not yet verified
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body ResendRequest true "Resend verification request"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 429 {object} response.ErrorResponse
// @Router /auth/resend-verification [post]
func (h *AuthHandler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var req ResendRequest

	if !DecodeAndValidate(w, r, &req) {
		return
	}

	res, _ := h.client.Auth.ResendVerification(
		r.Context(),
		&authv1.ResendVerificationRequest{
			Email: req.Email,
		},
	)

//	if err != nil {
//		response.HandleGRPCError(w, err)
//		return
//	}

	response.JSONSuccess(w, "If the account exists, a verification email has been sent", map[string]any{
		"success": res.Success,
	})
}

// ResetPassword godoc
// @Summary Request reset password
// @Description Send reset password Url if email valid
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body ResendRequest true "Request reset password"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 429 {object} response.ErrorResponse
// @Router /auth/reset-password [post]
func (h *AuthHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req ResendRequest

	if !DecodeAndValidate(w, r, &req) {
		return
	}

	res, _ := h.client.Auth.ResetPassword(
		r.Context(),
		&authv1.ResendVerificationRequest{
			Email: req.Email,
		},
	)

//	if err != nil {
//		response.HandleGRPCError(w, err)
//		return
//	}

	response.JSONSuccess(w, "If the account exists, a reset password email has been sent", map[string]any{
		"success": res.Success,
	})
}

// VerifyAccount godoc
// @Summary Verify user account
// @Description Verify email using token
// @Tags Auth
// @Produce json
// @Param token query string true "Verification token"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Router /auth/verify [get]
func (h *AuthHandler) VerifyAccount(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")

	if token == "" {
		response.JSONError(w, http.StatusBadRequest, "token is required", "BAD_REQUEST")
		return
	}

	res, err := h.client.Auth.VerifyAccount(r.Context(), &authv1.VerifyAccountRequest{
		Token: token,
	})

	if err != nil {
		response.HandleGRPCError(w, err)
		return
	}

	if !res.Success {
		response.JSONError(w, http.StatusBadRequest, "verification failed", "VERIFY_FAILED")
		return
	}

	response.JSONSuccess(w, "account verified", nil)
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
//		User: &UserDTO{
//			ID:    res.User.Id,
//			Email: res.User.Email,
//			Roles: res.User.Roles,
//		},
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
