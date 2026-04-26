package models

import (
	"github.com/DaniFX/ssg-nexus-sdk/pkg/nexus/repository"
)

// Costanti per tipizzazioni forti
const (
	DocCategoryIdentity = "IDENTITY_DOC"
	DocCategoryContract = "CONTRACT"
	DocCategoryInvoice  = "INVOICE_ATTACHMENT"

	ParentTypeEntity  = "ENTITY"
	ParentTypeInvoice = "INVOICE"
	ParentTypeProject = "PROJECT"
)

// Document rappresenta il modello dati standard per un file nel sistema Nexus
type Document struct {
	repository.NexusDoc // Eredita ID, CreatedAt, UpdatedAt, CreatedBy, ecc.

	FileName    string `firestore:"fileName" json:"fileName"`
	MimeType    string `firestore:"mimeType" json:"mimeType"`
	Size        int64  `firestore:"size" json:"size"`
	StoragePath string `firestore:"storagePath" json:"storagePath"`
	Category    string `firestore:"category" json:"category"`

	Metadata map[string]any `firestore:"metadata" json:"metadata"` // Es. expiryDate, version

	Relation Relation `firestore:"relation" json:"relation"`

	AccessControl AccessControl `firestore:"accessControl" json:"accessControl"`
}

type Relation struct {
	ParentType string `firestore:"parentType" json:"parentType"`
	ParentID   string `firestore:"parentId" json:"parentId"`
}

type AccessControl struct {
	IsPublic     bool     `firestore:"isPublic" json:"isPublic"`
	AllowedRoles []string `firestore:"allowedRoles" json:"allowedRoles"`
}
