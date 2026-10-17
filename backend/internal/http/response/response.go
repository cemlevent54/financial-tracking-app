package response

import (
	"encoding/json"
	"finans-app-backend/internal/apperr"
	"log"
	"net/http"
)

// Headers set by middleware.RequestMeta; error responses read them to say
// where the error happened without every handler passing the request along.
const (
	HeaderRequestID = "X-Request-ID"
	HeaderModule    = "X-Api-Module"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	Error   *ErrorBody  `json:"error,omitempty"`
}

// ErrorBody is the machine-readable part of an error response.
type ErrorBody struct {
	Code      string         `json:"code"`
	Module    string         `json:"module,omitempty"`
	RequestID string         `json:"request_id,omitempty"`
	Details   map[string]any `json:"details"`
}

func JSON(w http.ResponseWriter, statusCode int, data interface{}, message string) {
	write(w, statusCode, APIResponse{
		Success: statusCode >= 200 && statusCode < 300,
		Data:    data,
		Message: message,
	})
}

func write(w http.ResponseWriter, statusCode int, body APIResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(body)
}

func OK(w http.ResponseWriter, data interface{}, message string) {
	JSON(w, http.StatusOK, data, message)
}

func Created(w http.ResponseWriter, data interface{}, message string) {
	JSON(w, http.StatusCreated, data, message)
}

// Error writes err with the given status. If err carries an apperr code it is
// used as-is; otherwise the generic code for the status is attached and
// err's text is kept as the message.
func Error(w http.ResponseWriter, statusCode int, err error) {
	if statusCode >= http.StatusInternalServerError && statusCode != http.StatusBadGateway {
		InternalError(w, err)
		return
	}
	e, ok := apperr.From(err)
	if !ok {
		e = apperr.ByStatus(statusCode)
	}
	write(w, statusCode, APIResponse{Message: err.Error(), Error: body(w, e)})
}

// Fail writes err with the status defined in its catalog entry (500 for
// errors without a code).
func Fail(w http.ResponseWriter, err error) {
	if e, ok := apperr.From(err); ok {
		Error(w, e.Status, err)
		return
	}
	InternalError(w, err)
}

// InternalError logs the real error server-side (with module and request id,
// so it can be matched to what the client saw) and returns a generic 500,
// so internal details (DB errors, stack info, etc.) never leak into the API response.
func InternalError(w http.ResponseWriter, err error) {
	b := body(w, apperr.Internal)
	log.Printf("[%s] req=%s code=%s internal server error: %v", moduleOr(b.Module), b.RequestID, b.Code, err)
	write(w, http.StatusInternalServerError, APIResponse{Message: apperr.Internal.EN, Error: b})
}

func body(w http.ResponseWriter, e *apperr.Error) *ErrorBody {
	return &ErrorBody{
		Code:      e.Code,
		Module:    w.Header().Get(HeaderModule),
		RequestID: w.Header().Get(HeaderRequestID),
		Details:   e.Details,
	}
}

func moduleOr(m string) string {
	if m == "" {
		return "api"
	}
	return m
}
