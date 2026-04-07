package handler

import (
	"encoding/json"
	"fmt"
	contracts "xyliving-be/shared/contracts/amqp"
)

type UserHandler struct{
}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (h *UserHandler) HandleUserRegistered(body []byte) error {
	var envelope contracts.EventEnvelope

	if err := json.Unmarshal(body, &envelope); err != nil {
		return err
	}

	if envelope.Event != contracts.UserRegistered {
		return nil // ignore
	}

	// decode payload
	dataBytes, _ := json.Marshal(envelope.Data)

	var payload contracts.UserRegisteredData
	if err := json.Unmarshal(dataBytes, &payload); err != nil {
		return err
	}

	// 🔥 simulate sending email
	fmt.Println("📧 Send email to:", payload.Email)
	fmt.Println("🔗 Activation token:", payload.ActivationToken)

	return nil
}
