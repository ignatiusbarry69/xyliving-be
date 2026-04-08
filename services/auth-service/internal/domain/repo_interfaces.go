package domain

type UserRepository interface {
	Create(user *User) error
	GetByID(id string) (*User, error)
	UpdateStatus(userID string, status UserStatus) error	
}

type IdentityRepository interface {
	Create(identity *Identity) error
	FindByEmail(provider, email string) (*Identity, error)
}

type RefreshTokenRepository interface {
	Create(token *RefreshToken) error
	FindByHash(hash string) (*RefreshToken, error)
	Revoke(id string) error
}

type RoleRepository interface {
	GetRolesByUserID(userID string) ([]string, error)
	AssignRole(userID string, roleName string) error
}

type VerificationTokenRepository interface {
	Create(token *VerificationToken) error
	FindValid(hash, purpose string) (*VerificationToken, error)
	MarkUsed(id string) error
}
