// api/main.go
// Updated to handle the new structured JSON payload with ULID.

package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/streadway/amqp"
)

const (
	rabbitMQURLKey = "RABBITMQ_URL"
	secretTokenKey = "SECRET_TOKEN"
	queueName      = "analytics_events"
)

var (
	eventsProcessed uint64
	startTime       = time.Now()
)

// AnalyticsEvent defines the expected structure of the incoming JSON payload.
type AnalyticsEvent struct {
	Identifier       string          `json:"identifier"`       // ULID for the event
	EventIdentifier  string          `json:"eventIdentifier"`  // Name of the event, e.g., "worldCreate"
	SourceIdentifier string          `json:"sourceIdentifier"` // e.g., User ID
	Data             json.RawMessage `json:"data"`             // The nested JSON data
}

// Status represents the application's status metrics.
type Status struct {
	EventsProcessed uint64  `json:"events_processed"`
	Uptime          string  `json:"uptime"`
	UptimeSeconds   float64 `json:"uptime_seconds"`
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %s", msg, err)
	}
}

func connectToRabbitMQ(amqpURL string) *amqp.Connection {
	// ... (connection logic remains the same)
	var connection *amqp.Connection
	var err error
	for i := 0; i < 5; i++ {
		connection, err = amqp.Dial(amqpURL)
		if err == nil {
			log.Println("Successfully connected to RabbitMQ")
			return connection
		}
		log.Printf("Could not connect to RabbitMQ, retrying in 5 seconds... (%v)", err)
		time.Sleep(5 * time.Second)
	}
	failOnError(err, "Failed to connect to RabbitMQ after multiple retries")
	return nil
}

func main() {
	amqpURL := os.Getenv(rabbitMQURLKey)
	secretToken := os.Getenv(secretTokenKey)
	if amqpURL == "" || secretToken == "" {
		log.Fatalf("Environment variables %s and %s must be set.", rabbitMQURLKey, secretTokenKey)
	}

	conn := connectToRabbitMQ(amqpURL)
	defer conn.Close()
	ch, err := conn.Channel()
	failOnError(err, "Failed to open a channel")
	defer ch.Close()
	_, err = ch.QueueDeclare(queueName, true, false, false, false, nil)
	failOnError(err, "Failed to declare a queue")

	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if conn.IsClosed() {
			http.Error(w, "RabbitMQ connection is closed", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Status endpoint
	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		uptime := time.Since(startTime)
		status := Status{
			EventsProcessed: atomic.LoadUint64(&eventsProcessed),
			Uptime:          uptime.String(),
			UptimeSeconds:   uptime.Seconds(),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(status)
	})

	// Main Tracking Endpoint - Updated Logic
	mux.HandleFunc("/track", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if r.Header.Get("Authorization") != "Bearer "+secretToken {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// 1. Decode and validate the incoming JSON against our struct.
		var event AnalyticsEvent
		err := json.NewDecoder(r.Body).Decode(&event)
		if err != nil {
			http.Error(w, "Invalid JSON payload: "+err.Error(), http.StatusBadRequest)
			return
		}

		// 2. Perform basic validation.
		if event.Identifier == "" || event.EventIdentifier == "" || event.SourceIdentifier == "" {
			http.Error(w, "Missing required fields: identifier, eventIdentifier, or sourceIdentifier", http.StatusBadRequest)
			return
		}

		// 3. Re-marshal the validated event to send to the queue.
		//    This ensures the worker receives a clean, expected format.
		eventBody, err := json.Marshal(event)
		if err != nil {
			log.Printf("Failed to re-marshal event: %s", err)
			http.Error(w, "Failed to process request", http.StatusInternalServerError)
			return
		}

		// 4. Publish the message to RabbitMQ.
		err = ch.Publish(
			"", queueName, false, false,
			amqp.Publishing{
				ContentType:  "application/json",
				Body:         eventBody,
				DeliveryMode: amqp.Persistent,
			})
		if err != nil {
			log.Printf("Failed to publish a message: %s", err)
			http.Error(w, "Failed to process request", http.StatusInternalServerError)
			return
		}

		atomic.AddUint64(&eventsProcessed, 1)
		log.Printf("Accepted event %s (%s)", event.EventIdentifier, event.Identifier)
		w.WriteHeader(http.StatusAccepted)
		w.Write([]byte("Event accepted"))
	})

	log.Println("Analytics API server starting on port 8080...")
	err = http.ListenAndServe(":8080", mux)
	failOnError(err, "Failed to start server")
}
