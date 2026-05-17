package http

import (
	"encoding/json"
	"net/http"

	coreerrors "github.com/rolezin/rolezin-core/internal/platform/errors"
)

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

// writeErr converte AppError pra HTTP {error:{...}}.
func writeErr(w http.ResponseWriter, err error) {
	if ae, ok := coreerrors.As(err); ok {
		writeJSON(w, ae.Status, map[string]any{
			"error": map[string]any{
				"code":    ae.Code,
				"message": ae.Message,
				"details": ae.Details,
			},
		})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]any{
		"error": map[string]string{
			"code":    "INTERNAL_ERROR",
			"message": err.Error(),
		},
	})
}

func decodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}
