package repository

import "time"

// NexusDoc definisce la struttura minima per la persistenza in SSG Nexus
type NexusDoc struct {
	ID        string     `firestore:"id" json:"id"`
	CreatedAt time.Time  `firestore:"createdAt" json:"createdAt"`
	UpdatedAt time.Time  `firestore:"updatedAt" json:"updatedAt"`
	CreatedBy string     `firestore:"createdBy" json:"createdBy"`                     // Audit Log
	DeletedAt *time.Time `firestore:"deletedAt,omitempty" json:"deletedAt,omitempty"` // Soft Delete
	Immutable bool       `firestore:"immutable" json:"immutable"`                     // Blocco ERP
}
