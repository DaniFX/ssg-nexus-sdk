package nexus

import (
	"context"
	"net/http"
)

type NexusClient struct {
	httpClient *http.Client
}

// Do effettua una richiesta HTTP iniettando gli header di identità dal contesto
func (nc *NexusClient) Do(ctx context.Context, req *http.Request) (*http.Response, error) {
	identity := FromContext(ctx) // Usa la funzione già presente nell'SDK
	req.Header.Set(string(UserIDKey), identity.UserID)
	req.Header.Set(string(RoleKey), identity.Role)

	return nc.httpClient.Do(req)
}
