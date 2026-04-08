package messaging

const (
	ActivateAccountQueue = "activate_user_account"
)


type UserRegisteredData struct {
	UserID          string `json:"user_id"`
	Email           string `json:"email"`
	ActivationToken string `json:"activation_token"`
}
