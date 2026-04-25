package repository

import (
	"context"
	"errors"
	"github.com/DaniFX/ssg-nexus-sdk/pkg/nexus" 
	"cloud.google.com/go/firestore"
)

type Repository struct {
	client     *firestore.Client
	collection string
}

func NewRepository(client *firestore.Client, collection string) *Repository {
	return &Repository{
		client:     client,
		collection: collection,
	}
}

// Create inserisce un nuovo documento applicando l'Audit Log e i Timestamp
func (r *Repository) Create(ctx context.Context, id string, data map[string]interface{}) error {
	identity := nexus.FromContext(ctx)

	// Iniezione automatica dei metadati ERP
	data["id"] = id
	data["createdAt"] = firestore.ServerTimestamp
	data["updatedAt"] = firestore.ServerTimestamp
	data["createdBy"] = identity.UserID

	_, err := r.client.Collection(r.collection).Doc(id).Set(ctx, data)
	return err
}

// IsLocked verifica se un documento è contrassegnato come immutabile (es. Fattura ISSUED)
func (r *Repository) IsLocked(ctx context.Context, id string) (bool, error) {
	doc, err := r.client.Collection(r.collection).Doc(id).Get(ctx)
	if err != nil {
		return false, err
	}

	// Cerca il flag immutable o uno stato che blocca la modifica
	immutable, _ := doc.Data()["immutable"].(bool)
	status, _ := doc.Data()["status"].(string)

	return immutable || status == "ISSUED", nil
}

// Update aggiorna un documento solo se non è locked
func (r *Repository) Update(ctx context.Context, id string, updates []firestore.Update) error {
	locked, err := r.IsLocked(ctx, id)
	if err != nil {
		return err
	}
	if locked {
		// Restituisce l'errore standard previsto dai Global Standards
		return errors.New(nexus.ErrImmutableRecord)
	}

	// Aggiunge sempre l'updatedAt
	updates = append(updates, firestore.Update{Path: "updatedAt", Value: firestore.ServerTimestamp})

	_, err = r.client.Collection(r.collection).Doc(id).Update(ctx, updates)
	return err
}

// SoftDelete imposta il campo deletedAt invece di rimuovere fisicamente il record dal database
func (r *Repository) SoftDelete(ctx context.Context, id string) error {
	locked, err := r.IsLocked(ctx, id)
	if err != nil {
		return err
	}
	if locked {
		return errors.New(nexus.ErrImmutableRecord)
	}

	_, err = r.client.Collection(r.collection).Doc(id).Update(ctx, []firestore.Update{
		{Path: "deletedAt", Value: firestore.ServerTimestamp},
		{Path: "updatedAt", Value: firestore.ServerTimestamp},
	})
	return err
}
