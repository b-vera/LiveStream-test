package middleware

import (
	"livestream/auth"
	"livestream/utils"
	"net/http"
	"strings"
)

// verifica el JWT antes de acceder al stream
func ProtectStream(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			utils.SendError(w, http.StatusUnauthorized, "Token requerido")
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			utils.SendError(w, http.StatusUnauthorized, "Formato inválido")
			return
		}

		_, err := auth.VerifyToken(tokenString)
		if err != nil {
			utils.SendError(w, http.StatusUnauthorized, "Token inválido")
			return
		}

		next(w, r)
	}
}
