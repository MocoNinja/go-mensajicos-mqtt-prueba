package main

import (
	"fmt"
	"log"
	"os"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/joho/godotenv"
)

// --- Configuration ---
const (
	brokerHost = "miniServer.local"
	mqttPort   = "1883"
	mqttUser   = "javierito"
	topicName  = "hello-mqtt-spring"
	clientID   = "javierito-mqtt-consumer"
)

// Define a message handler function
// This function is executed every time a message is received on the subscribed topic
var messagePubHandler mqtt.MessageHandler = func(client mqtt.Client, msg mqtt.Message) {
	// The payload contains the message body (like msg.Value in AMQP)
	fmt.Printf("Received message on topic %s: %s\n", msg.Topic(), msg.Payload())
	// In MQTT, the Paho library handles the automatic acknowledgement (QoS 0 or 1)
	// or relies on the broker/client for QoS 2. No explicit AcceptMessage call is needed.
}

// Define handler for when the connection is lost
var connectLostHandler mqtt.ConnectionLostHandler = func(client mqtt.Client, err error) {
	log.Printf("Connection lost: %v", err)
}

func main() {
	// Load environment variables for password
	_ = godotenv.Load()
	mqttPass := os.Getenv("PASS")
	if mqttPass == "" {
		log.Fatal("PASS environment variable missing")
	}

	// 1. Configure the MQTT client options
	opts := mqtt.NewClientOptions()
	opts.AddBroker(fmt.Sprintf("tcp://%s:%s", brokerHost, mqttPort))
	opts.SetClientID(clientID)
	opts.SetUsername(mqttUser)
	opts.SetPassword(mqttPass)
	
	// Set the handlers
	opts.SetDefaultPublishHandler(messagePubHandler)
	opts.OnConnectionLost = connectLostHandler
	
	// Setting a timeout for initial connection
	opts.SetConnectTimeout(30 * time.Second)

	// 2. Create and start the client
	client := mqtt.NewClient(opts)
	
	// Connect to the broker
	token := client.Connect()
	if token.Wait() && token.Error() != nil {
		log.Fatalf("Connecting to MQTT broker failed: %v", token.Error())
	}

	log.Printf("Successfully connected to MQTT broker (%s) and subscribing to topic: %s", brokerHost, topicName)

	// 3. Subscribe to the topic
	// QoS 1 (Quality of Service) ensures messages are delivered at least once.
	// You can use 0 (at most once) or 2 (exactly once) depending on your needs.
	subToken := client.Subscribe(topicName, 1, nil)
	if subToken.Wait() && subToken.Error() != nil {
		log.Fatalf("Subscription failed: %v", subToken.Error())
	}

	// 4. Keep the main function running indefinitely to listen for messages
	// Messages will be processed asynchronously by the messagePubHandler.
	select {} 
}