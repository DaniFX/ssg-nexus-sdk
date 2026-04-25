package nexus

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Guard verifica che le richieste in arrivo abbiano gli header di sistema obbligatori
// da usare su tutte le rotte private dei microservizi.
func Guard() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetHeader("X-Nexus-User-ID")
		role := c.GetHeader("X-Nexus-Role")
		traceID := c.GetHeader("X-Nexus-Trace-ID")

		if userID == "" {
			Failure(c, http.StatusUnauthorized, ErrUnauthorized, "Richiesta respinta: identità Nexus mancante", nil)
			c.Abort()
			return
		}

		// Inietta i valori nel contesto request
		ctx := context.WithValue(c.Request.Context(), UserIDKey, userID)
		ctx = context.WithValue(ctx, RoleKey, role)
		ctx = context.WithValue(ctx, TraceIDKey, traceID)

		// Aggiorna la request di Gin con il nuovo contesto arricchito
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}
