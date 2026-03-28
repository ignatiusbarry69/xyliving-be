package grpc

import (
	"context"
	"errors"
	"strings"
	"xyliving-be/services/auth-service/internal/service"
	authv1 "xyliving-be/shared/proto/auth/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type AuthHandler struct {
	authv1.UnimplementedAuthServiceServer
	svc *service.AuthService
}

func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

func (h *AuthHandler) Logout(
	ctx context.Context,
	req *authv1.LogoutRequest,
) (*authv1.LogoutResponse, error) {

	err := h.svc.Logout(req.RefreshToken)
	if err != nil {
		return nil, err
	}

	return &authv1.LogoutResponse{
		Success: true,
	}, nil
}

func (h *AuthHandler) Login(
	ctx context.Context,
	req *authv1.LoginRequest,
) (*authv1.AuthResponse, error) {

	user, access, refresh, exp, err := h.svc.Login(req.Email, req.Password)
	if err != nil {
		switch err {
		case service.ErrInvalidCredentials:
			return nil, status.Error(codes.Unauthenticated, err.Error())

		case service.ErrAccountInactive:
			return nil, status.Error(codes.PermissionDenied, err.Error())

		default:
			return nil, status.Error(codes.Internal, "internal server error")
		}
	}

	return &authv1.AuthResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    exp,
		User: &authv1.User{
			Id:    user.ID,
			Email: req.Email,
			Roles: []string{"user"},
		},
	}, nil
}

func (h *AuthHandler) Register(
	ctx context.Context,
	req *authv1.RegisterRequest,
) (*authv1.AuthResponse, error) {

	user, access, refresh, exp, err := h.svc.Register(req.Email, req.Password)
	if err != nil {
		return nil, err
	}

	return &authv1.AuthResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    exp,
		User: &authv1.User{
			Id:    user.ID,
			Email: req.Email,
			Roles: []string{"user"},
		},
	}, nil
}

func (h *AuthHandler) RefreshToken(
	ctx context.Context,
	req *authv1.RefreshTokenRequest,
) (*authv1.AuthResponse, error) {

	access, refresh, exp, err := h.svc.RefreshToken(req.RefreshToken)
	if err != nil {
//		return nil, err
		switch err {
		case service.ErrInvalidCredentials:
			return nil, status.Error(codes.Unauthenticated, err.Error())

		case service.ErrAccountInactive:
			return nil, status.Error(codes.PermissionDenied, err.Error())

		default:
			return nil, status.Error(codes.Internal, "internal server error")
		}
	}

	return &authv1.AuthResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    exp,
	}, nil
}

func (h *AuthHandler) GetMe(
	ctx context.Context,
	req *authv1.GetMeRequest,
) (*authv1.GetMeResponse, error) {

	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil, errors.New("missing metadata")
	}

	authHeader := md["authorization"]
	if len(authHeader) == 0 {
		return nil, errors.New("missing authorization header")
	}

	token := strings.TrimPrefix(authHeader[0], "Bearer ")

	user, roles, err := h.svc.GetMe(token)
	if err != nil {
		return nil, err
	}

	return &authv1.GetMeResponse{
		User: &authv1.User{
			Id:    user.ID,
			Roles: roles,
		},
	}, nil
}
