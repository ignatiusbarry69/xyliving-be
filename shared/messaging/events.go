package messaging

const (
	TriggerMailerQueue = "trigger_mailer_queue"
)


type SendTokenViaEmail struct {
	UserID          string `json:"user_id"`
	Email           string `json:"email"`
	Token string `json:"token"`
}
