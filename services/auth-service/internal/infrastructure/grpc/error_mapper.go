package grpc

import (
	"errors"
	"xyliving-be/services/auth-service/internal/domain"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func MapServiceErrorToGRPC(err error) error {
	if err == nil {
		return nil
	}
	
	switch {
	case errors.Is(err, domain.ErrInvalidCredentials):
		return status.Error(codes.Unauthenticated, err.Error())
		
	case errors.Is(err, domain.ErrAccountInactive):
		return status.Error(codes.PermissionDenied, err.Error())
		
	case errors.Is(err, domain.ErrUserNotFound):
		return status.Error(codes.NotFound, err.Error())
		
	case errors.Is(err, domain.ErrDuplicateEmail):
		return status.Error(codes.AlreadyExists, err.Error())
		
	case errors.Is(err, domain.ErrInvalidToken):
		return status.Error(codes.Unauthenticated, err.Error())
		
	case errors.Is(err, domain.ErrTokenAlreadyUsed):
		return status.Error(codes.AlreadyExists, err.Error())

	case errors.Is(err, domain.ErrRefreshTokenRevoked):
		return status.Error(codes.Unauthenticated, err.Error())
		
	case errors.Is(err, domain.ErrRefreshTokenExpired):
		return status.Error(codes.Unauthenticated, err.Error())
		
	case errors.Is(err, domain.ErrInvalidRefreshToken):
		return status.Error(codes.Unauthenticated, err.Error())
		
	default:
		// For unknown errors, return Internal
		return status.Error(codes.Internal, "internal server error")
	}
}
