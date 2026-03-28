package handler

import (
	"encoding/json"
	"net/http"

	"xyliving-be/services/api-gateway/internal/response"
	"xyliving-be/services/api-gateway/internal/validator"
)


func DecodeAndValidate(w http.ResponseWriter, r *http.Request, dst interface{}) bool {

	// Decode JSON
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		response.JSONError(w, http.StatusBadRequest, "invalid JSON body", "INVALID_JSON")
		return false
	}

	// Validate struct
	if err := validator.ValidateStruct(dst); err != nil {
		response.JSONError(w, http.StatusBadRequest, err.Error(), "VALIDATION_ERROR")
		return false
	}

	return true
}
