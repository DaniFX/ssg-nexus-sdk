package nexus

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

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

func StartGatewayHandshake(def ServiceDefinition) {
	gatewayURL := os.Getenv("GATEWAY_URL")
	serviceURL := os.Getenv("SERVICE_URL")
	internalSecret := os.Getenv("INTERNAL_SECRET")

	if gatewayURL == "" || serviceURL == "" || internalSecret == "" {
		log.Println("⚠️ GATEWAY_URL, SERVICE_URL o INTERNAL_SECRET non definiti. Handshake disabilitato.")
		return
	}

	jsonData, err := json.Marshal(def)
	if err != nil {
		log.Printf("❌ Errore marshal discovery doc: %v", err)
		return
	}

	go func() {
		client := &http.Client{Timeout: 10 * time.Second}

		for i := 0; i < 5; i++ {
			req, _ := http.NewRequest("POST", gatewayURL+"/internal/register", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("X-Internal-Secret", internalSecret)
			req.Header.Set("X-Service-Url", serviceURL)

			resp, err := client.Do(req)
			if err == nil {
				if resp.StatusCode == http.StatusOK {
					log.Println("✅ Handshake con il Gateway completato con successo!")
					resp.Body.Close()
					return
				}
				log.Printf("⚠️ Handshake rifiutato con status: %d", resp.StatusCode)
				resp.Body.Close()
			} else {
				log.Printf("⚠️ Errore connessione al Gateway: %v", err)
			}

			log.Printf("⏳ Riprovo tra 5 secondi... (tentativo %d/5)", i+1)
			time.Sleep(5 * time.Second)
		}
		log.Println("❌ Impossibile registrarsi al Gateway dopo 5 tentativi.")
	}()
}
