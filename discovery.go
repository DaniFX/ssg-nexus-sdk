package nexus

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ServiceDefinition rappresenta il JSON che il Gateway si aspetta
type ServiceDefinition struct {
	ServiceName string                 `json:"serviceName"`
	Version     string                 `json:"version"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	Endpoints   []Endpoint             `json:"endpoints"`
}

// Endpoint descrive una singola API esposta dal microservizio
type Endpoint struct {
	Path         string                 `json:"path"`
	Method       string                 `json:"method"`
	Summary      string                 `json:"summary"`
	AuthRequired bool                   `json:"authRequired"`
	InputSchema  map[string]interface{} `json:"inputSchema,omitempty"`
	OutputSchema map[string]interface{} `json:"outputSchema,omitempty"`
	RateLimit    *RateLimit             `json:"rateLimit,omitempty"`
}

// RateLimit opzionale per proteggere endpoint specifici
type RateLimit struct {
	RequestsPerMinute int `json:"requestsPerMinute"`
	Burst             int `json:"burst"`
}

// DiscoveryHandler è un helper che restituisce direttamente l'handler per Gin
// Il microservizio deve solo passargli la sua definizione statica.
func DiscoveryHandler(def ServiceDefinition) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Risponde semplicemente con il 200 OK e il JSON del contratto
		c.JSON(http.StatusOK, def)
	}
}

// RegisterDiscovery è una funzione di utilità per registrare la rotta /_discover su un router Gin
func RegisterDiscovery(router *gin.Engine, def ServiceDefinition) {
	router.GET("/_discover", DiscoveryHandler(def))
}
