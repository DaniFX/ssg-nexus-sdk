package nexus

import (
	"context"
	"fmt"
	"strings"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/auth"
	"google.golang.org/api/option"
)

// Authenticator gestisce la validazione dei token Firebase
type Authenticator struct {
	client *auth.Client
}

// NewAuthenticator crea una nuova istanza dell'autenticatore.
// Se credentialsJSON è vuoto, utilizzerà le credenziali di default dell'ambiente GCP (es. Cloud Run).
func NewAuthenticator(ctx context.Context, projectID string, credentialsJSON []byte) (*Authenticator, error) {
	var opt option.ClientOption
	if len(credentialsJSON) > 0 {
		opt = option.WithCredentialsJSON(credentialsJSON)
	}

	conf := &firebase.Config{ProjectID: projectID}

	var app *firebase.App
	var err error

	if opt != nil {
		app, err = firebase.NewApp(ctx, conf, opt)
	} else {
		// Ideale per ambienti nativi GCP (Cloud Run)
		app, err = firebase.NewApp(ctx, conf)
	}

	if err != nil {
		return nil, fmt.Errorf("errore inizializzazione firebase app: %v", err)
	}

	client, err := app.Auth(ctx)
	if err != nil {
		return nil, fmt.Errorf("errore inizializzazione firebase auth client: %v", err)
	}

	return &Authenticator{client: client}, nil
}

// VerifyToken controlla la validità del JWT e restituisce l'Identity dell'utente
func (a *Authenticator) VerifyToken(ctx context.Context, authHeader string) (*Identity, error) {
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		return nil, fmt.Errorf("header Authorization mancante o non valido")
	}

	idToken := strings.TrimPrefix(authHeader, "Bearer ")

	// Validazione crittografica e verifica della scadenza tramite Firebase
	token, err := a.client.VerifyIDToken(ctx, idToken)
	if err != nil {
		return nil, fmt.Errorf("token non valido o scaduto: %v", err)
	}

	// Estrazione del ruolo dai Custom Claims. Di default impostiamo "user".
	role, ok := token.Claims["role"].(string)
	if !ok {
		role = "user"
	}

	return &Identity{
		UserID:  token.UID,
		Role:    role,
		TraceID: "", // Sarà popolato dal Gateway
	}, nil
}
