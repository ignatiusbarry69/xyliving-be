package contracts

const (
	// User domain events
	UserRegistered = "user.registered"
	UserActivated  = "user.activated"
)



type UserRegisteredData struct {
	UserID          string `json:"user_id"`
	Email           string `json:"email"`
	ActivationToken string `json:"activation_token"`
}
