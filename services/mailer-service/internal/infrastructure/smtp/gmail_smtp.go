package smtp

import (
	"crypto/tls"
	"fmt"
	"log"
	"net/smtp"
)

//fkio jsro xbrr jjqf
type SMTPClient struct {
	host     string
	port     int
	username string
	password string
	from     string
}

func NewSMTPClient(host string, port int, username, password, from string) *SMTPClient {
	return &SMTPClient{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
	}
}

func (s *SMTPClient) Send(to, subject, body string) error {
	addr := fmt.Sprintf("%s:%d", s.host, s.port)

	msg := []byte(fmt.Sprintf(
		"From: %s\r\n"+
			"To: %s\r\n"+
			"Subject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n"+
			"%s",
		s.from, to, subject, body,
	))

	log.Printf("message email: %s",msg)
	auth := smtp.PlainAuth("", s.username, s.password, s.host)

	conn, err := tls.Dial("tcp", addr, &tls.Config{
		ServerName: s.host,
	})
	if err != nil {
	log.Printf("dial err: %s",err)
		return err
	}

	c, err := smtp.NewClient(conn, s.host)
	if err != nil {
	log.Printf("createnewclient err: %s",err)
		return err
	}

	if err := c.Auth(auth); err != nil {
	log.Printf("auth err: %s",err)
		return err
	}

	if err := c.Mail(s.from); err != nil {
	log.Printf("mail err: %s",err)
		return err
	}

	if err := c.Rcpt(to); err != nil {
	log.Printf("mail err: %s",err)
		return err
	}

	w, err := c.Data()
	if err != nil {
	log.Printf("mail err: %s",err)
		return err
	}

	_, err = w.Write(msg)
	if err != nil {
	log.Printf("mail err: %s",err)
		return err
	}

	if err := w.Close(); err != nil {
	log.Printf("mail err: %s",err)
		return err
	}

	return c.Quit()
}

