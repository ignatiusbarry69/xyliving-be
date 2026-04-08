package events

import (
	"encoding/json"
	"fmt"
	"xyliving-be/shared/contracts"
	"xyliving-be/shared/messaging"
)

type AuthHandler struct{
}

func NewAuthHandler() *AuthHandler {
	return &AuthHandler{}
}

func (h *AuthHandler) HandleUserRegistered(envelope contracts.AmqpMessage) error {

	if envelope.Event != contracts.AccountRegistered {
		return nil // ignore
	}

	// decode payload
	dataBytes, _ := json.Marshal(envelope.Data)

	var payload messaging.UserRegisteredData
	if err := json.Unmarshal(dataBytes, &payload); err != nil {
		return err
	}

	// 🔥 simulate sending email
	fmt.Println("📧 Send email to:", payload.Email)
	fmt.Println("🔗 Activation token:", payload.ActivationToken)

	return nil
}
