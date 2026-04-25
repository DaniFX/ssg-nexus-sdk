package nexus

import (
	"github.com/gin-gonic/gin"
)

// StandardResponse è il wrapper obbligatorio per tutte le API
type StandardResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
	Error   *NexusError `json:"error,omitempty"`
}

// Success invia una risposta positiva
func Success(c *gin.Context, data interface{}, meta interface{}) {
	c.JSON(200, StandardResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	})
}

// Failure invia una risposta di errore standardizzata
func Failure(c *gin.Context, httpCode int, errCode string, message string, details interface{}) {
	c.JSON(httpCode, StandardResponse{
		Success: false,
		Error: &NexusError{
			Code:    errCode,
			Message: message,
			Details: details,
		},
	})
}
