package main

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const payloadSize = 4 * 1024 * 1024 // 4 MB

var payload []byte

func init() {
	log.Println("Generating 4MB payload...")
	byteToRepeat := []byte{'a'}
	payload = bytes.Repeat(byteToRepeat, payloadSize)
	log.Println("Payload generation complete.")
}

func largePayloadHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, err := w.Write(payload)
	if err != nil {
		log.Printf("Error writing payload: %v", err)
	}
}

func mongoHandler(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		http.Error(w, "Failed to connect to MongoDB", http.StatusInternalServerError)
		log.Printf("Error connecting to MongoDB: %v", err)
		return
	}
	defer func() {
		if err = client.Disconnect(ctx); err != nil {
			log.Printf("Error disconnecting from MongoDB: %v", err)
		}
	}()

	err = client.Ping(ctx, nil)
	if err != nil {
		http.Error(w, "Failed to ping MongoDB", http.StatusInternalServerError)
		log.Printf("Error pinging MongoDB: %v", err)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprintln(w, "Successfully connected and pinged MongoDB! 👍")
}

func main() {

	http.HandleFunc("/", largePayloadHandler)

	http.HandleFunc("/mongo", mongoHandler)

	log.Println("Server is running on http://localhost:8082")

	log.Printf("Serving a %d MB payload at '/'", payloadSize/(1024*1024))

	log.Println("Serving MongoDB ping test at '/mongo'")

	log.Fatal(http.ListenAndServe(":8082", nil))

}
