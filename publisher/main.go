package main

import (
	"context"
	"fmt"
	"log"
	"time"

	dapr "github.com/dapr/go-sdk/client"
)

func main() {
	client, err := dapr.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	t := time.NewTicker(5 * time.Second)
	taskNo := 1
	for t := range t.C {
		err = client.PublishEvent(context.Background(), "rmq-pubsub", "jobs", []byte(fmt.Sprintf(`{"taskNo":"%d","time":"%s"}`, taskNo, t.String())))
		if err != nil {
			log.Println(err)
		}

	}
}
