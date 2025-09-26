package main

import (
	"fmt"
	"io"
	"net/http"
	"os"

	amqp "github.com/rabbitmq/amqp091-go"
)

func main() {
	conn, err := getRabbitMQConnection()
	failOnError(err)
	defer conn.Close()
	channel, err := conn.Channel()
	failOnError(err)
	defer channel.Close()
	queueName := getEnv("RMQ_QUEUE_NAME", "ayushQ")
	q, err := channel.QueueDeclare(queueName, false, true, false, false, nil)
	// initialize the server
	mux := http.NewServeMux()
	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	mux.HandleFunc("/sendToQ", func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		//send to queue
		defer r.Body.Close()
		bodyBytes, err := io.ReadAll(r.Body)
		msg := amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte(bodyBytes),
		}
		err = channel.PublishWithContext(ctx, "", q.Name, false, false, msg)
		failOnError(err)
		fmt.Fprintf(w, "Message sent to queue")
	})
	server.ListenAndServe()
}

func getEnv(key string, def string) string {
	value, ok := os.LookupEnv(key)
	if !ok {
		return def
	}
	return value
}

func getRMQAddress() string {
	UserName := getEnv("RMQ_USERNAME", "guest")
	Password := getEnv("RMQ_PASSWORD", "guest")
	Port := getEnv("RMQ_PORT", "5672")
	Host := getEnv("RMQ_HOST", "localhost")
	return fmt.Sprintf("amqp://%s:%s@%s:%s/", UserName, Password, Host, Port)
}

func getRabbitMQConnection() (*amqp.Connection, error) {
	address := getRMQAddress()
	connection, err := amqp.Dial(address)
	if err != nil {
		return nil, err
	}
	return connection, nil
}

func failOnError(e error) {
	if e != nil {
		panic(e)
	}
}
