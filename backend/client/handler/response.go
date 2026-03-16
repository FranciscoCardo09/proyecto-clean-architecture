// Capa: client/handler
//
// Helpers de respuesta HTTP compartidos por todos los handlers.
// writeJSON serializa cualquier valor a JSON y escribe el status code.
// writeError construye el envelope {"error": "..."} estándar del sistema.
// Centralizar aquí evita que cada handler reimplemente el mismo patrón.
package handler

import (
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
