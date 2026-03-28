package response

import (
	"net/http"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func HandleGRPCError(w http.ResponseWriter, err error) {

	st, ok := status.FromError(err)
	if !ok {
		JSONError(w, http.StatusInternalServerError, "internal server error", "INTERNAL_ERROR")
		return
	}

	switch st.Code() {

	case codes.Unauthenticated:
		JSONError(w, http.StatusUnauthorized, st.Message(), "UNAUTHENTICATED")

	case codes.PermissionDenied:
		JSONError(w, http.StatusForbidden, st.Message(), "FORBIDDEN")

	case codes.NotFound:
		JSONError(w, http.StatusNotFound, st.Message(), "NOT_FOUND")

	case codes.InvalidArgument:
		JSONError(w, http.StatusBadRequest, st.Message(), "BAD_REQUEST")

	case codes.AlreadyExists:
		JSONError(w, http.StatusConflict, st.Message(), "ALREADY_EXISTS")
		
	case codes.FailedPrecondition:
		JSONError(w, http.StatusPreconditionFailed, st.Message(), "FAILED_PRECONDITION")
		
	case codes.ResourceExhausted:
		JSONError(w, http.StatusTooManyRequests, st.Message(), "RATE_LIMITED")
		
	default:
		JSONError(w, http.StatusInternalServerError, "internal server error", "INTERNAL_ERROR")
	}
}
