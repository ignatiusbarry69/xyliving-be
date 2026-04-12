package domain

type SmtpClient interface {
	Send(to string, subject string, body string) error 
}
