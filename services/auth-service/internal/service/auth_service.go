package service

import (
	"log"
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
	verificationRepo  domain.VerificationTokenRepository
//	publisher         domain.EventPublisher
	jwtManager        *types.JWTManager
}

func NewAuthService(
	userRepo domain.UserRepository,
	identityRepo domain.IdentityRepository,
	refreshTokenRepo domain.RefreshTokenRepository,
	roleRepo domain.RoleRepository,
	verificationRepo  domain.VerificationTokenRepository,
//	publisher         domain.EventPublisher,
	jwtManager *types.JWTManager,
) *AuthService {
	return &AuthService{
		userRepo:         userRepo,
		identityRepo:     identityRepo,
		refreshTokenRepo: refreshTokenRepo,
		roleRepo: 		  roleRepo,
		verificationRepo: verificationRepo,
	//	publisher: 		  publisher,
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
		return "", "", 0, domain.ErrInvalidRefreshToken
	}

	user, err := s.userRepo.GetByID(rt.UserID)
	if err != nil {
		return "", "", 0, err
	}

	if user.Status != domain.UserStatusActive {
		return "", "", 0, domain.ErrAccountInactive
	}

	// 3. check revoked
	if rt.RevokedAt != nil {
		return "", "", 0, domain.ErrRefreshTokenRevoked
	}

	// 4. check expiry
	if time.Now().After(rt.ExpiresAt) {
		return "", "", 0, domain.ErrRefreshTokenExpired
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

func (s *AuthService) EmailVerification(email string) (*domain.User, string, error) {
	// 1. check existing
	existing, _ := s.identityRepo.FindByEmail("local", email)
	if existing == nil {//TODO add log jaeger here
		return nil, "", nil
	}

	user, _ := s.userRepo.GetByID(existing.UserID)
	if user.Status != domain.UserStatusInactive {
		return nil, "", nil
	}
	// 6. generate verification token
	rawVerif, hashedVerif, err := types.GenerateVerificationToken()
	if err != nil {
		return nil, "", nil
	}

	// 7. store token (HASH ONLY)
	err = s.verificationRepo.Create(&domain.VerificationToken{
		UserID:    user.ID,
		TokenHash: hashedVerif,
		Purpose:   "email_verification",
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	if err != nil {
		return nil, "", nil
	}

	return user, rawVerif, nil
}

func (s *AuthService) ResetPassword(email string) (*domain.User, string, error) {
	log.Printf("reset pawwrod")
	// 1. check existing
	existing, _ := s.identityRepo.FindByEmail("local", email)
	if existing == nil {//TODO add log jaeger here
		return nil, "", nil
	}

	user, _ := s.userRepo.GetByID(existing.UserID)
//	if user.Status != domain.UserStatusInactive {
//	log.Printf("user inactive")
//		return nil, "", nil
//	}
	// 6. generate verification token
	rawVerif, hashedVerif, err := types.GenerateVerificationToken()
	if err != nil {
	log.Printf("fail generate token")
		return nil, "", nil
	}

	// 7. store token (HASH ONLY)
	err = s.verificationRepo.Create(&domain.VerificationToken{
		UserID:    user.ID,
		TokenHash: hashedVerif,
		Purpose:   "reset_password",
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	if err != nil {

	log.Printf("fail create token")
		return nil, "", nil
	}

	return user, rawVerif, nil
}

func (s *AuthService) Register(email, password string) (*domain.User, string, string, string, int64, error) {
	// 1. check existing
	existing, _ := s.identityRepo.FindByEmail("local", email)
	if existing != nil {
		return nil, "", "", "", 0, domain.ErrDuplicateEmail
	}

	// 2. hash password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", "", "", 0, err
	}

	// 3. create user
	user := &domain.User{
		Status: domain.UserStatusInactive,
	}

	if err := s.userRepo.Create(user); err != nil {
		return nil, "", "", "", 0, err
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
		return nil, "", "", "", 0, err
	}

	if err := s.roleRepo.AssignRole(user.ID, "user"); err != nil {
		return nil, "", "", "", 0, err
	}

	// 6. generate verification token
	rawVerif, hashedVerif, err := types.GenerateVerificationToken()
	if err != nil {
		return nil, "", "", "", 0, err
	}

	// 7. store token (HASH ONLY)
	err = s.verificationRepo.Create(&domain.VerificationToken{
		UserID:    user.ID,
		TokenHash: hashedVerif,
		Purpose:   "email_verification",
		ExpiresAt: time.Now().Add(24 * time.Hour),
	})
	if err != nil {
		return nil, "", "", "", 0, err
	}
	log.Println("DEBUG: about to publish user.registered")
	// 8. ublish event (DO NOT FAIL REGISTER)
	//if s.publisher != nil {
	//	log.Println("DEBUG: publisher exists")
	//	log.Printf("DEBUG: publisher type = %T\n", s.publisher)
	//	err = s.publisher.PublishUserRegistered(user.ID, email, rawToken)
	//	if err != nil {
	//		log.Println("failed to publish user.registered:", err)
	//	}
	//}else{
	//	log.Println("DEBUG: publisher is NIL")
	//}

	// fetch roles
	roles, err := s.roleRepo.GetRolesByUserID(user.ID)
	if err != nil {
		return nil, "", "", "", 0, err
	}
	access, refresh, exp, err := s.issueTokens(user.ID, roles)
	if err != nil {
		return nil, "", "", "", 0, err
	}

	return user, access, refresh, rawVerif, exp, nil
}

func (s *AuthService) Login(email, password string) (*domain.User, string, string, int64, error) {
	// 1. find identity
	identity, err := s.identityRepo.FindByEmail("local", email)
	if err != nil {
		return nil, "", "", 0, err
	}
	if identity == nil {
		return nil, "", "", 0, domain.ErrInvalidCredentials
	}

	// 2. compare password
	if identity.PasswordHash == nil {
		return nil, "", "", 0, domain.ErrInvalidCredentials
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(*identity.PasswordHash),
		[]byte(password),
	)
	if err != nil {
		return nil, "", "", 0, domain.ErrInvalidCredentials
	}

	// 3.5 cek is active account
	user, err := s.userRepo.GetByID(identity.UserID)
	if err != nil {
		return nil, "", "", 0, err
	}

	if user.Status != domain.UserStatusActive {
		return nil, "", "", 0, domain.ErrAccountInactive
	}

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
		return nil, nil, domain.ErrInvalidToken
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return nil, nil, domain.ErrInvalidToken
	}

	rolesInterface, ok := claims["roles"].([]interface{})
	if !ok {
		return nil, nil, domain.ErrInvalidToken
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

func (s *AuthService) VerifyAccount(token string) error {
	hash := types.HashToken(token)

	record, err := s.verificationRepo.FindValid(
		hash,
		"email_verification",
	)
	if err != nil {
		return err
	}

	// activate user
	err = s.userRepo.UpdateStatus(
		record.UserID,
		domain.UserStatusActive,
	)
	if err != nil {
		return err
	}

	// mark token used
	err = s.verificationRepo.MarkUsed(record.ID)
	if err != nil {
		return err
	}

	return nil
}
