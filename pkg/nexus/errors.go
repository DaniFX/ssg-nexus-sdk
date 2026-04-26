package nexus

// Standard Nexus Error Codes
const (
	ErrUnauthorized     = "ERR_UNAUTHORIZED"
	ErrForbidden        = "ERR_FORBIDDEN"
	ErrNotFound         = "ERR_NOT_FOUND"
	ErrImmutableRecord  = "ERR_IMMUTABLE_RECORD"
	ErrValidationFailed = "ERR_VALIDATION_FAILED"
	ErrInternal         = "ERR_INTERNAL"
	ErrFileNotFound     = "ERR_FILE_NOT_FOUND"
	ErrInvalidFileType  = "ERR_INVALID_FILE_TYPE"
	ErrFileTooLarge     = "ERR_FILE_TOO_LARGE"
	ErrStorageUpload    = "ERR_STORAGE_UPLOAD_FAILED"
	ErrSignedURLError   = "ERR_SIGNED_URL_GENERATION"
)

// NexusError rappresenta la struttura standard di un errore nel sistema
type NexusError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}
