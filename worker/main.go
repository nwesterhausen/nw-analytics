package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/streadway/amqp"
)

const (
	rabbitMQURLKey = "RABBITMQ_URL"
	databaseURLKey = "DATABASE_URL"
	queueName      = "analytics_events"
)

// AnalyticsEvent defines the structure of the message from RabbitMQ.
type AnalyticsEvent struct {
	Identifier       string          `json:"identifier"`
	EventIdentifier  string          `json:"eventIdentifier"`
	SourceIdentifier string          `json:"sourceIdentifier"`
	Data             json.RawMessage `json:"data"`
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

func connectToDB(dbURL string) *sql.DB {
	// ... (connection logic remains the same)
	var db *sql.DB
	var err error
	for i := 0; i < 5; i++ {
		db, err = sql.Open("postgres", dbURL)
		if err == nil {
			err = db.Ping()
			if err == nil {
				log.Println("Successfully connected to PostgreSQL")
				return db
			}
		}
		log.Printf("Could not connect to PostgreSQL, retrying in 5 seconds... (%v)", err)
		time.Sleep(5 * time.Second)
	}
	failOnError(err, "Failed to connect to PostgreSQL after multiple retries")
	return nil
}

func startHealthCheckServer(rabbitConn *amqp.Connection, db *sql.DB) {
	// ... (health check server logic remains the same)
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if rabbitConn.IsClosed() {
			http.Error(w, "Health check failed: RabbitMQ connection is closed.", http.StatusInternalServerError)
			return
		}
		if err := db.Ping(); err != nil {
			http.Error(w, "Health check failed: PostgreSQL connection error.", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})
	log.Println("Health check server starting on port 8081...")
	go func() {
		if err := http.ListenAndServe(":8081", mux); err != nil {
			log.Fatalf("Health check server failed: %s", err)
		}
	}()
}

func main() {
	amqpURL := os.Getenv(rabbitMQURLKey)
	dbURL := os.Getenv(databaseURLKey)
	if amqpURL == "" || dbURL == "" {
		log.Fatalf("Environment variables %s and %s must be set.", rabbitMQURLKey, databaseURLKey)
	}

	conn := connectToRabbitMQ(amqpURL)
	defer conn.Close()
	ch, err := conn.Channel()
	failOnError(err, "Failed to open a channel")
	defer ch.Close()
	q, err := ch.QueueDeclare(queueName, true, false, false, false, nil)
	failOnError(err, "Failed to declare a queue")
	db := connectToDB(dbURL)
	defer db.Close()

	startHealthCheckServer(conn, db)

	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	failOnError(err, "Failed to register a consumer")

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			var event AnalyticsEvent
			err := json.Unmarshal(d.Body, &event)
			if err != nil {
				log.Printf("Error decoding message body: %v. Discarding.", err)
				d.Ack(false) // Acknowledge and discard malformed message
				continue
			}

			// The SQL INSERT statement now matches the new table structure.
			sqlStatement := `
                INSERT INTO events (id, event_identifier, source_identifier, data)
                VALUES ($1, $2, $3, $4)`

			_, err = db.Exec(sqlStatement, event.Identifier, event.EventIdentifier, event.SourceIdentifier, event.Data)
			if err != nil {
				log.Printf("Failed to insert event %s into database: %v", event.Identifier, err)
				d.Nack(false, true) // Nack and requeue for another attempt
			} else {
				log.Printf("Successfully inserted event %s (%s)", event.EventIdentifier, event.Identifier)
				d.Ack(false) // Acknowledge successful processing
			}
		}
	}()

	log.Println("Worker is waiting for messages. To exit press CTRL+C")
	<-forever
}
