package main

import (
	"fmt"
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
	msgs, err := channel.Consume(q.Name, "", true, false, false, false, nil)
	failOnError(err)
	for msg := range msgs {
		fmt.Println("The message is:", string(msg.Body))
	}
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
