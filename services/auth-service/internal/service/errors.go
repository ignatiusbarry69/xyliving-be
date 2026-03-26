// errors.go
package service

import "errors"

var (
    ErrInvalidCredentials = errors.New("invalid credentials")
    ErrAccountInactive    = errors.New("account not active")
    ErrUserNotFound       = errors.New("user not found")
    ErrDuplicateEmail     = errors.New("email already exists")
)
