package service

import (
	"errors"
	"time"
	"xyliving-be/services/auth-service/internal/domain"
	"xyliving-be/services/auth-service/pkg/types"

	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	userRepo          domain.UserRepository
	identityRepo      domain.IdentityRepository
	refreshTokenRepo  domain.RefreshTokenRepository
	roleRepo     	  domain.RoleRepository
	jwtManager        *types.JWTManager
}

func NewAuthService(
	userRepo domain.UserRepository,
	identityRepo domain.IdentityRepository,
	refreshTokenRepo domain.RefreshTokenRepository,
	roleRepo domain.RoleRepository,
	jwtManager *types.JWTManager,
) *AuthService {
	return &AuthService{
		userRepo:         userRepo,
		identityRepo:     identityRepo,
		refreshTokenRepo: refreshTokenRepo,
		roleRepo: 		  roleRepo,
		jwtManager:       jwtManager,
	}
}

func (s *AuthService) issueTokens(userID string, roles []string) (string, string, int64, error) {
	// access token
	accessToken, expiresIn, err := s.jwtManager.GenerateAccessToken(userID, roles)
	if err != nil {
		return "", "", 0, err
	}

	// refresh token
	refreshToken, err := types.GenerateRandomToken()
	if err != nil {
		return "", "", 0, err
	}

	hash := types.HashToken(refreshToken)

	rt := &domain.RefreshToken{
		UserID:    userID,
		TokenHash: hash,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
	}

	if err := s.refreshTokenRepo.Create(rt); err != nil {
		return "", "", 0, err
	}

	return accessToken, refreshToken, expiresIn, nil
}

func (s *AuthService) RefreshToken(refreshToken string) (string, string, int64, error) {
	// 1. hash incoming token
	hash := types.HashToken(refreshToken)

	// 2. find in DB
	rt, err := s.refreshTokenRepo.FindByHash(hash)
	if err != nil {
		return "", "", 0, err
	}
	if rt == nil {
		return "", "", 0, errors.New("invalid refresh token")
	}

	user, err := s.userRepo.GetByID(rt.UserID)
	if err != nil {
		return "", "", 0, err
	}

	if user.Status != domain.UserStatusActive {
		return "", "", 0, ErrAccountInactive
	}

	// 3. check revoked
	if rt.RevokedAt != nil {
		return "", "", 0, errors.New("refresh token revoked")
	}

	// 4. check expiry
	if time.Now().After(rt.ExpiresAt) {
		return "", "", 0, errors.New("refresh token expired")
	}

	// 5. revoke old token (rotation)
	if err := s.refreshTokenRepo.Revoke(rt.ID); err != nil {
		return "", "", 0, err
	}

	// 6. issue new tokens
//	roles := []string{"user"} // later from DB
	roles, err := s.roleRepo.GetRolesByUserID(rt.UserID)
	if err != nil {
		return "", "", 0, err
	}

	return s.issueTokens(rt.UserID, roles)
}

func (s *AuthService) Register(email, password string) (*domain.User, string, string, int64, error) {
	// 1. check existing
	existing, _ := s.identityRepo.FindByEmail("local", email)
	if existing != nil {
		return nil, "", "", 0, errors.New("email already registered")
	}

	// 2. hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", "", 0, err
	}

	// 3. create user
	user := &domain.User{
		Status: domain.UserStatusInactive,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, "", "", 0, err
	}

	// 4. identity
	pw := string(hash)

	identity := &domain.Identity{
		UserID:        user.ID,
		Provider:      "local",
		Email:         email,
		PasswordHash:  &pw,
		EmailVerified: false,
	}

	if err := s.identityRepo.Create(identity); err != nil {
		return nil, "", "", 0, err
	}

	// 5. roles (temporary hardcoded)
//	roles := []string{"user"}
// assign default role
	if err := s.roleRepo.AssignRole(user.ID, "user"); err != nil {
		return nil, "", "", 0, err
	}

	// fetch roles
	roles, err := s.roleRepo.GetRolesByUserID(user.ID)
	if err != nil {
		return nil, "", "", 0, err
	}
	// 6. access token
//	accessToken, expiresIn, err := s.jwtManager.GenerateAccessToken(user.ID, roles)
//	if err != nil {
//		return nil, "", "", 0, err
//	}
//
//	// 7. refresh token
//	refreshToken, err := types.GenerateRandomToken()
//	if err != nil {
//		return nil, "", "", 0, err
//	}
//
//	hashToken := types.HashToken(refreshToken)
//
//	rt := &domain.RefreshToken{
//		UserID:    user.ID,
//		TokenHash: hashToken,
//		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
//	}
//
//	if err := s.refreshTokenRepo.Create(rt); err != nil {
//		return nil, "", "", 0, err
//	}
//
//	return user, accessToken, refreshToken, expiresIn, nil
	access, refresh, exp, err := s.issueTokens(user.ID, roles)
	if err != nil {
		return nil, "", "", 0, err
	}

	return user, access, refresh, exp, nil
}

func (s *AuthService) Login(email, password string) (*domain.User, string, string, int64, error) {
	// 1. find identity
	identity, err := s.identityRepo.FindByEmail("local", email)
	if err != nil {
		return nil, "", "", 0, err
	}
	if identity == nil {
		return nil, "", "", 0, ErrInvalidCredentials
	}

	// 2. compare password
	if identity.PasswordHash == nil {
		return nil, "", "", 0, ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(*identity.PasswordHash),
		[]byte(password),
	)
	if err != nil {
		return nil, "", "", 0, ErrInvalidCredentials
	}

	// 3. get user (we need this now)
//	user := &domain.User{
//		ID: identity.UserID,
//	}
//
	// 3.5 cek is active account
	user, err := s.userRepo.GetByID(identity.UserID)
	if err != nil {
		return nil, "", "", 0, err
	}

	if user.Status != domain.UserStatusActive {
		return nil, "", "", 0, ErrAccountInactive
	}
	// later: fetch full user + roles from DB

//	roles := []string{"user"}
	roles, err := s.roleRepo.GetRolesByUserID(identity.UserID)
	if err != nil {
		return nil, "", "", 0, err
	}

	// 4. issue tokens
	access, refresh, exp, err := s.issueTokens(user.ID, roles)
	if err != nil {
		return nil, "", "", 0, err
	}

	return user, access, refresh, exp, nil
}

func (s *AuthService) Logout(refreshToken string) error {
	hash := types.HashToken(refreshToken)

	rt, err := s.refreshTokenRepo.FindByHash(hash)
	if err != nil {
		return err
	}
	if rt == nil {
		// already gone → treat as success (idempotent)
		return nil
	}

	if rt.RevokedAt != nil {
		return nil
	}

	return s.refreshTokenRepo.Revoke(rt.ID)
}

func (s *AuthService) GetMe(accessToken string) (*domain.User, []string, error) {
	claims, err := s.jwtManager.Verify(accessToken)
	if err != nil {
		return nil, nil, errors.New("invalid token")
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return nil, nil, errors.New("invalid token")
	}

	rolesInterface, ok := claims["roles"].([]interface{})
	if !ok {
		return nil, nil, errors.New("invalid token")
	}

	var roles []string
	for _, r := range rolesInterface {
		roles = append(roles, r.(string))
	}

	user := &domain.User{
		ID: userID,
	}

	return user, roles, nil
}
