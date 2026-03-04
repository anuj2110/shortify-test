package response

import (
	"bytes"
	"encoding/json"
	"net/http"
)

func WriteJSON(w http.ResponseWriter, status int, v any, headers map[string]string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	for k, val := range headers {
		w.Header().Set(k, val)
	}

	if status == http.StatusNoContent || status == http.StatusNotModified {
		w.WriteHeader(status)
		return
	}

	if v == nil {
		w.WriteHeader(status)
		return
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)

	if err := enc.Encode(v); err != nil {
		// Still safe to write 500 here since we haven't written headers/body yet.
		w.WriteHeader(http.StatusInternalServerError)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"error": map[string]any{
				"code":    "ENCODING_FAILED",
				"message": "Internal server error",
			},
		})
		return
	}

	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}