package response

import (
	"net/http"

	"shortify/internal/transport/http/httperr"
)

type Envelope struct {
	Data  any              `json:"data,omitempty"`
	Error *httperr.Problem `json:"error,omitempty"`
}

// Success helpers

func OK(w http.ResponseWriter, data any) {
	WriteJSON(w, http.StatusOK, Envelope{Data: data}, nil)
}

func Created(w http.ResponseWriter, data any, location string) {
	h := map[string]string{}
	if location != "" {
		h["Location"] = location
	}
	WriteJSON(w, http.StatusCreated, Envelope{Data: data}, h)
}

func NoContent(w http.ResponseWriter) {
	WriteJSON(w, http.StatusNoContent, nil, nil)
}

// Error helper

func Error(w http.ResponseWriter, err error) {
	status, prob := httperr.ToHTTP(err)
	WriteJSON(w, status, Envelope{Error: &prob}, nil)
}

// Result helper: one-liner for handlers.
// - On error: ignores successStatus/data/headers and writes mapped error.
// - On success: writes Envelope{data} with the provided status + headers.
func Result(w http.ResponseWriter, successStatus int, data any, err error, headers map[string]string) {
	if err != nil {
		status, prob := httperr.ToHTTP(err)
		WriteJSON(w, status, Envelope{Error: &prob}, nil)
		return
	}
	WriteJSON(w, successStatus, Envelope{Data: data}, headers)
}