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

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
//	var req struct {
//		Email    string `json:"email"`
//		Password string `json:"password"`
//	}
//
//	json.NewDecoder(r.Body).Decode(&req)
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

	response.JSONSuccess(w, "login successful", res)
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
//	var req struct {
//		Email    string `json:"email"`
//		Password string `json:"password"`
//	}
//
//	json.NewDecoder(r.Body).Decode(&req)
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

	response.JSONSuccess(w, "register successful", res)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	//var req struct {
	//	RefreshToken string `json:"refresh_token"`
	//}

	//json.NewDecoder(r.Body).Decode(&req)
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

	response.JSONSuccess(w, "token refreshed", res)
}

func (h *AuthHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserContextKey).(*authv1.User)
	if !ok {
		response.JSONError(w, http.StatusUnauthorized, "unauthorized", "UNAUTHORIZED")
		return
	}
	response.JSONSuccess(w, "user fetched", user)
}
