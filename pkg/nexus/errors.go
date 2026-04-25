package nexus

// Standard Nexus Error Codes
const (
	ErrUnauthorized     = "ERR_UNAUTHORIZED"
	ErrForbidden        = "ERR_FORBIDDEN"
	ErrNotFound         = "ERR_NOT_FOUND"
	ErrImmutableRecord  = "ERR_IMMUTABLE_RECORD"
	ErrValidationFailed = "ERR_VALIDATION_FAILED"
	ErrInternal         = "ERR_INTERNAL"
)

// NexusError rappresenta la struttura standard di un errore nel sistema
type NexusError struct {
	Code    string      `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}
