package shared

import (
	"encoding/base64"
	"encoding/json"
)

// Page representa um cursor opaco passado entre cliente e servidor.
// Mantemos sempre como string opaca pra poder mudar o formato interno
// sem quebrar a API (ex.: trocar cursor por keyset).
type Page struct {
	Cursor string `json:"cursor,omitempty"`
	Limit  int    `json:"limit,omitempty"`
}

// CursorEncode codifica em base64 url-safe.
func CursorEncode(v any) (string, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// CursorDecode lê base64 → struct genérico.
func CursorDecode(s string, dst any) error {
	if s == "" {
		return nil
	}
	b, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, dst)
}
