package storage

import (
	"fmt"
	"time"

	"cloud.google.com/go/storage"
)

type GCSClient struct {
	bucketName string
}

func NewGCSClient(bucketName string) *GCSClient {
	return &GCSClient{
		bucketName: bucketName,
	}
}

// GenerateUploadURL crea un Signed URL (metodo PUT) valido per un tempo limitato.
// Consente al frontend di caricare direttamente su GCS in sicurezza.
func (g *GCSClient) GenerateUploadURL(objectName string, mimeType string, expiresInMinutes int) (string, error) {
	opts := &storage.SignedURLOptions{
		Scheme:  storage.SigningSchemeV4,
		Method:  "PUT",
		Expires: time.Now().Add(time.Duration(expiresInMinutes) * time.Minute),
		Headers: []string{
			fmt.Sprintf("Content-Type:%s", mimeType),
		},
	}

	// La firma avviene tramite le credenziali di default dell'ambiente GCP (es. Cloud Run Service Account)
	url, err := storage.SignedURL(g.bucketName, objectName, opts)
	if err != nil {
		return "", err
	}

	return url, nil
}

// GenerateDownloadURL crea un Signed URL (metodo GET) per permettere a utenti autorizzati
// di scaricare un documento protetto (non pubblico).
func (g *GCSClient) GenerateDownloadURL(objectName string, expiresInMinutes int) (string, error) {
	opts := &storage.SignedURLOptions{
		Scheme:  storage.SigningSchemeV4,
		Method:  "GET",
		Expires: time.Now().Add(time.Duration(expiresInMinutes) * time.Minute),
	}

	url, err := storage.SignedURL(g.bucketName, objectName, opts)
	if err != nil {
		return "", err
	}

	return url, nil
}
