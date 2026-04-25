package nexus

import "context"

type contextKey string

const (
	UserIDKey  contextKey = "X-Nexus-User-ID"
	RoleKey    contextKey = "X-Nexus-Role"
	TraceIDKey contextKey = "X-Nexus-Trace-ID"
)

// Identity contiene le informazioni dell'utente che effettua la richiesta
type Identity struct {
	UserID  string
	Role    string
	TraceID string
}

// FromContext estrae l'identità dal context.Context di Go
func FromContext(ctx context.Context) Identity {
	uid, _ := ctx.Value(UserIDKey).(string)
	role, _ := ctx.Value(RoleKey).(string)
	trace, _ := ctx.Value(TraceIDKey).(string)

	return Identity{
		UserID:  uid,
		Role:    role,
		TraceID: trace,
	}
}

// HasRole è un helper per verificare rapidamente i permessi
func HasRole(ctx context.Context, requiredRole string) bool {
	identity := FromContext(ctx)
	return identity.Role == requiredRole || identity.Role == "admin" // admin bypass
}
