package httpx

import (
	"encoding/json"
	"net/http"
)

func Respond(w http.ResponseWriter, status int, message string, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(GenericResponse{
		Message: message,
		Data:    data,
	})
	if err != nil {
		RespondError(w, http.StatusInternalServerError, err)
	}
}

func RespondError(w http.ResponseWriter, status int, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	var message string
	switch status {
	case http.StatusBadRequest:
		message = BadRequest
	case http.StatusUnauthorized:
		message = AuthorizationRequired
	case http.StatusForbidden:
		message = Forbidden
	case http.StatusNotFound:
		message = NotFound
	case http.StatusInternalServerError:
		message = InternalServerError
	}
	json.NewEncoder(w).Encode(&ErrorResponse{
		Error:   true,
		Message: message,
	})
}
