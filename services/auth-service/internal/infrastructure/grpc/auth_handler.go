package grpc

import (
	"context"
	"errors"
	"strings"
	"xyliving-be/services/auth-service/internal/events"
	"xyliving-be/services/auth-service/internal/service"
	authv1 "xyliving-be/shared/proto/auth/v1"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

type AuthHandler struct {
	authv1.UnimplementedAuthServiceServer
	svc *service.AuthService
	pub *events.AuthEventPublisher
}

func NewAuthHandler(server *grpc.Server, svc *service.AuthService, publisher *events.AuthEventPublisher) *AuthHandler {
	handler := &AuthHandler{
		svc: svc,
		pub: publisher,
	}
	authv1.RegisterAuthServiceServer(server, handler)
	return handler
}

func (h *AuthHandler) Logout(
	ctx context.Context,
	req *authv1.LogoutRequest,
) (*authv1.LogoutResponse, error) {

	err := h.svc.Logout(req.RefreshToken)
	if err != nil {
		return nil, MapServiceErrorToGRPC(err)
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
		return nil, MapServiceErrorToGRPC(err)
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

	user, access, refresh, rawVerif, exp, err := h.svc.Register(req.Email, req.Password)
	if err != nil {
		return nil, MapServiceErrorToGRPC(err)
	}

	h.pub.PublishAccountCreated(ctx, user.ID, req.Email, rawVerif)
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

func (h *AuthHandler) ResendVerification(
	ctx context.Context,
	req *authv1.ResendVerificationRequest,
) (*authv1.ResendVerificationResponse, error) {

	user, rawVerif, _ := h.svc.EmailVerification(req.Email)
//	if err != nil {
//		return nil, MapServiceErrorToGRPC(err)
//	}
	if user != nil || rawVerif != "" {
		h.pub.PublishAccountCreated(ctx, user.ID, req.Email, rawVerif)
	}
	return &authv1.ResendVerificationResponse{
		Success: true,
	}, nil
}

func (h *AuthHandler) ResetPassword(
	ctx context.Context,
	req *authv1.ResendVerificationRequest,
) (*authv1.ResendVerificationResponse, error) {

	user, rawVerif, _ := h.svc.ResetPassword(req.Email)
	if user != nil || rawVerif != "" {
		h.pub.PublishResetPasswordRequest(ctx, user.ID, req.Email, rawVerif)
	}
	return &authv1.ResendVerificationResponse{
		Success: true,
	}, nil
}

func (h *AuthHandler) VerifyAccount(
	ctx context.Context,
	req *authv1.VerifyAccountRequest,
) (*authv1.VerifyAccountResponse, error) {

	err := h.svc.VerifyAccount(req.Token)
	if err != nil {
		return nil, MapServiceErrorToGRPC(err)
	}

//	h.pub.PublishAccountCreated(ctx, user.ID, req.Email, hashedVerif)
	return &authv1.VerifyAccountResponse{
		Success: true,
	}, nil
}
func (h *AuthHandler) RefreshToken(
	ctx context.Context,
	req *authv1.RefreshTokenRequest,
) (*authv1.AuthResponse, error) {

	access, refresh, exp, err := h.svc.RefreshToken(req.RefreshToken)
	if err != nil {
		return nil, MapServiceErrorToGRPC(err)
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
		return nil, MapServiceErrorToGRPC(err)
	}

	return &authv1.GetMeResponse{
		User: &authv1.User{
			Id:    user.ID,
			Roles: roles,
		},
	}, nil
}
