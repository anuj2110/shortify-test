package httperr

import (
	"errors"
	"net/http"

	"shortify/internal/apperr"
)

type Problem struct {
	Domain  string      `json:"domain,omitempty"`
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}

func ToHTTP(err error) (int, Problem) {
	if err == nil {
		return http.StatusOK, Problem{}
	}

	var ae *apperr.Error
	if errors.As(err, &ae) {
		return kindToStatus(ae.Kind), Problem{
			Domain:  ae.Domain,
			Code:    ae.Code,
			Message: ae.Message,
			Details: ae.Details,
		}
	}

	// Unknown error type → internal
	return http.StatusInternalServerError, Problem{
		Code:    "INTERNAL",
		Message: "Internal server error",
	}
}

func kindToStatus(k apperr.Kind) int {
	switch k {
	case apperr.KindValidation:
		return http.StatusBadRequest
	case apperr.KindNotFound:
		return http.StatusNotFound
	case apperr.KindConflict:
		return http.StatusConflict
	case apperr.KindUnauthorized:
		return http.StatusUnauthorized
	case apperr.KindForbidden:
		return http.StatusForbidden
	case apperr.KindRateLimited:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}