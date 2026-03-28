package response

import (
	"encoding/json"
	"net/http"
)

func JSONSuccess(w http.ResponseWriter, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": message,
		"data":    data,
	})
}

func JSONError(w http.ResponseWriter, status int, message string, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	res := map[string]interface{}{
		"success": false,
		"message": message,
	}

	if code != "" {
		res["code"] = code
	}

	json.NewEncoder(w).Encode(res)
}
