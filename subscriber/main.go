package main

import (
	"context"
	"log"

	common "github.com/dapr/go-sdk/service/common"
	daprd "github.com/dapr/go-sdk/service/http"
)

func main() {
	s := daprd.NewService(":8080")

	s.AddTopicEventHandler(&common.Subscription{
		PubsubName: "rmq-pubsub",
		Topic:      "jobs",
		Route:      "/jobs",
	}, jobHandler)

	log.Println("Subscriber Started")
	panic(s.Start())
}

func jobHandler(ctx context.Context, e *common.TopicEvent) (retry bool, err error) {

	log.Println("Received:", string(e.RawData))
	return false, nil
}
