// Capa: client/handler
//
// Middleware HTTP del sistema.
// RequireUserID extrae el header X-User-ID de cada request y lo inyecta en el contexto.
// Todos los endpoints protegidos usan este middleware; si el header falta, responde 400
// antes de llegar al handler. UserIDFromContext es el punto de lectura centralizado
// para que los handlers obtengan el ID del usuario autenticado.
package handler

import (
	"context"
	"net/http"
)

type contextKey string

const userIDKey contextKey = "userID"

func RequireUserID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID := r.Header.Get("X-User-ID")
		if userID == "" {
			writeError(w, http.StatusBadRequest, "X-User-ID header is required")
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func UserIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(userIDKey).(string)
	return id
}
