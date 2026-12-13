package api

import (
	"encoding/json"
	"net/http"
)

// respuestaError representa el formato JSON de los errores de la API.
type respuestaError struct {
	Error string `json:"error"`
}

// responderError devuelve un error HTTP en formato JSON.
func responderError(w http.ResponseWriter, mensaje string, codigo int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(codigo)

	json.NewEncoder(w).Encode(respuestaError{
		Error: mensaje,
	})
}
