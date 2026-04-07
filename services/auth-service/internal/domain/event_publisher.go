package domain

type EventPublisher interface {
	PublishUserRegistered(userID, email, token string) error
}
