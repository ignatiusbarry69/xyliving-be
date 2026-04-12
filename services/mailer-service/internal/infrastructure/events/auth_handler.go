package events

import (
	"encoding/json"
	"fmt"
	"xyliving-be/services/mailer-service/internal/service"
	"xyliving-be/shared/contracts"
	"xyliving-be/shared/messaging"
)

type AuthHandler struct{
	s *service.MailerService
}

func NewAuthHandler(s *service.MailerService) *AuthHandler {
	return &AuthHandler{
		s: s,	
	}
}

func (h *AuthHandler) HandleUserRegistered(envelope contracts.AmqpMessage) error {

	if envelope.Event != contracts.AccountRegistered {
		return nil // ignore
	}

	// decode payload
	dataBytes, _ := json.Marshal(envelope.Data)

	var payload messaging.SendTokenViaEmail
	if err := json.Unmarshal(dataBytes, &payload); err != nil {
		return err
	}

	// 🔥 simulate sending email
	fmt.Println("📧 Send email to:", payload.Email)
	fmt.Println("🔗 Activation token:", payload.Token)

	h.s.SendVerificationEmail(payload.Email, payload.Token)

	return nil
}

func (h *AuthHandler) HandleResetPassword(envelope contracts.AmqpMessage) error {

	if envelope.Event != contracts.ResetPassword {
		return nil // ignore
	}

	// decode payload
	dataBytes, _ := json.Marshal(envelope.Data)

	var payload messaging.SendTokenViaEmail
	if err := json.Unmarshal(dataBytes, &payload); err != nil {
		return err
	}

	// 🔥 simulate sending email
	fmt.Println("📧 Send email to:", payload.Email)
	fmt.Println("🔗 Reset password token:", payload.Token)

	h.s.SendPasswordReset(payload.Email, payload.Token)

	return nil
}
